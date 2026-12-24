package usage

import (
	"fmt"
	"math"
	"strconv"

	"reins/internal/ui/shared"
)

// 图表几何遵循用量图表契约：固定高 260pt，宽度跟随测量值且下限 320pt，
// 内边距上 16、右 16、下 30、左 60。
const (
	chartHeight      = 260
	chartMinWidth    = 320
	chartPadTop      = 16
	chartPadBottom   = 30
	chartPadLeft     = 60
	chartPadRight    = 16
	chartInnerHeight = chartHeight - chartPadTop - chartPadBottom
)

type chartTick struct {
	X     float64
	Y     float64
	Label string
}

func chartViewWidth(measured float64) float64 {
	if measured < chartMinWidth {
		return chartMinWidth
	}
	return measured
}

func chartInnerWidth(viewWidth float64) float64 {
	return viewWidth - float64(chartPadLeft+chartPadRight)
}

func chartXAt(index, count int, hourMode bool, innerWidth float64) float64 {
	if hourMode {
		if count <= 0 {
			return float64(chartPadLeft)
		}
		return float64(chartPadLeft) + ((float64(index)+0.5)/float64(count))*innerWidth
	}
	last := count - 1
	if last <= 0 {
		return float64(chartPadLeft) + innerWidth/2
	}
	return float64(chartPadLeft) + (float64(index)/float64(last))*innerWidth
}

func chartYAt(value, maxY, innerHeight float64) float64 {
	return float64(chartPadTop) + innerHeight - (value/maxY)*innerHeight
}

func chartGridTicks(maxY float64) []chartTick {
	ratios := []float64{0, 0.25, 0.5, 0.75, 1}
	ticks := make([]chartTick, 0, len(ratios))
	for _, ratio := range ratios {
		ticks = append(ticks, chartTick{
			Y:     chartYAt(maxY*ratio, maxY, chartInnerHeight),
			Label: shared.FormatTokenCount(maxY * ratio),
		})
	}
	return ticks
}

func chartXTicks(axis []string, hourMode bool, innerWidth float64) []chartTick {
	count := len(axis)
	if count == 0 {
		return nil
	}
	if hourMode {
		const hourBounds = 24
		maxLabels := int(math.Floor(innerWidth/24)) + 1
		step := hourBounds
		for _, divisor := range []int{1, 2, 3, 4, 6, 8, 12, 24} {
			if hourBounds/divisor+1 <= maxLabels {
				step = divisor
				break
			}
		}
		ticks := make([]chartTick, 0, hourBounds/step+1)
		for hour := 0; hour <= hourBounds; hour += step {
			ticks = append(ticks, chartTick{
				X:     float64(chartPadLeft) + (float64(hour)/float64(hourBounds))*innerWidth,
				Label: strconv.Itoa(hour),
			})
		}
		return ticks
	}
	maxLabels := int(math.Floor(innerWidth/40)) + 1
	step := max(1, int(math.Ceil(float64(count)/float64(maxLabels))))
	ticks := make([]chartTick, 0, (count+step-1)/step)
	for index := 0; index < count; index += step {
		bucket := axis[index]
		label := bucket
		if len(label) > 5 {
			label = label[5:]
		}
		ticks = append(ticks, chartTick{
			X:     chartXAt(index, count, false, innerWidth),
			Label: label,
		})
	}
	return ticks
}

func chartHoverIndex(x float64, count int, hourMode bool, innerWidth float64) int {
	if count <= 0 {
		return -1
	}
	last := count - 1
	if last <= 0 {
		return 0
	}
	ratio := (x - float64(chartPadLeft)) / innerWidth
	if hourMode {
		clamped := math.Min(1, math.Max(0, ratio))
		index := int(math.Floor(clamped * float64(count)))
		if index > last {
			index = last
		}
		return index
	}
	index := int(math.Round(ratio * float64(last)))
	if index < 0 {
		return 0
	}
	if index > last {
		return last
	}
	return index
}

func chartTooltipTitle(bucket string, hourMode bool) string {
	if !hourMode {
		return bucket
	}
	hour, ok := parseHourBucket(bucket)
	if !ok {
		return bucket
	}
	return fmt.Sprintf("%s:00–%d:00", bucket, hour+1)
}

func clampCenteredOffset(center, bubbleWidth, containerWidth float64) float64 {
	half := bubbleWidth / 2
	minimum := half
	maximum := math.Max(minimum, containerWidth-half)
	return math.Min(math.Max(center, minimum), maximum)
}
