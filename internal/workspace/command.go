// command.go：通用外部命令执行器（对齐 mod.rs 的 run_command）：管道排空与
// Windows 隐藏子进程窗口。stdio 与 Rust Command::output() 对齐：stdin 关闭
// （git 不会停下来等凭据输入），stdout/stderr 管道捕获；管道必须由排空
// goroutine 持续读取，否则子进程输出塞满缓冲区后会卡住，永远等不到退出。
package workspace

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// runCommand 执行外部命令并收集 stderr/stdout 作为错误摘要。context 是错误
// 前缀，与 Rust Command::output() 的调用口径一致。
func runCommand(cmd *exec.Cmd, context string) error {
	hideChildConsole(cmd)
	cmd.Stdin = nil // exec.Cmd 缺省即 /dev/null（stdin 关闭）

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("%s：无法执行命令：%v", context, err)
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("%s：无法执行命令：%v", context, err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("%s：无法执行命令：%v", context, err)
	}

	stdoutDrained := make(chan []byte, 1)
	stderrDrained := make(chan []byte, 1)
	go drainPipe(stdoutPipe, stdoutDrained)
	go drainPipe(stderrPipe, stderrDrained)

	waitErr := cmd.Wait()
	stdoutBytes := <-stdoutDrained
	stderrBytes := <-stderrDrained

	if waitErr == nil {
		return nil
	}

	stderr := strings.TrimSpace(string(stderrBytes))
	stdout := strings.TrimSpace(string(stdoutBytes))
	message := stderr
	if message == "" {
		message = stdout
	}
	if message == "" {
		// 两侧都空时退回退出状态本身（Rust format!("exit status {status}")）。
		message = waitErr.Error()
	}
	return fmt.Errorf("%s：%s", context, message)
}

// drainPipe 读空管道并投递结果；读错误按 EOF 收尾（Rust read_to_end 的
// `let _ =` 同口径：排空失败不改变退出状态判定）。
func drainPipe(pipe io.ReadCloser, out chan<- []byte) {
	var buffer bytes.Buffer
	_, _ = io.Copy(&buffer, pipe)
	_ = pipe.Close()
	out <- buffer.Bytes()
}
