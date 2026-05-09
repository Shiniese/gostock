package indicators

import "math"

// 原地清理浮点数组中的NaN（非数字）值，将所有NaN替换为0
//
// 参数:
//
//	arr: 待处理的浮点型切片，会直接修改原切片的内容
func cleanNan(arr []float64) {
	for i, v := range arr {
		if math.IsNaN(v) {
			arr[i] = 0
		}
	}
}

// 原地清理浮点数组中的Inf（无穷大）值，将正无穷、负无穷都替换为0
//
// 参数:
//
//	arr: 待处理的浮点型切片，会直接修改原切片的内容
func cleanInf(arr []float64) {
	for i, v := range arr {
		if math.IsInf(v, 0) {
			arr[i] = 0
		}
	}
}

// 将数组向右偏移n个位置，左侧空出的位置用fill值填充，返回新数组，原数组不受影响
//
// 参数:
//
//	arr: 原始数组
//	n: 偏移量，必须为非负整数，偏移n位后原数组最后n个元素会被丢弃
//	fill: 左侧填充值
//
// 返回值:
//
//	偏移后的新数组，长度和原数组一致
//
// 注意:
//
//	若n >= 数组长度，返回的数组所有元素都为fill值
func shift(arr []float64, n int, fill float64) []float64 {
	out := make([]float64, len(arr))

	for i := range n {
		out[i] = fill
	}

	copy(out[n:], arr[:len(arr)-n])

	return out
}

// 安全获取数组中指定索引偏移前的元素，避免索引越界
//
//	参数 arr: 目标数组
//	参数 i: 当前索引
//	参数 shift: 向前偏移的位数（非负整数），比如shift=1表示取i的前1位元素
//
// 返回值:
//
//	若i - shift >= 0，返回arr[i-shift]，否则返回0
//
// 适用于时序指标计算中需要访问历史数据、避免数组下标越界的场景
func safeShift(arr []float64, i, shift int) float64 {
	if i-shift >= 0 {
		return arr[i-shift]
	}
	return 0
}

// 计算数组的一阶差分（相邻元素的差值），返回新数组，原数组不受影响
//
// 参数:
//
//	arr: 原始数组
//
// 返回值:
//
//	差分结果数组，长度和原数组一致：第一个元素固定为0，从第二个元素开始为 arr[i] - arr[i-1]
//
// 注意:
//
//	若输入数组为空，返回空数组
func diff(arr []float64) []float64 {
	out := make([]float64, len(arr))
	if len(arr) > 0 {
		out[0] = 0
		for i := 1; i < len(arr); i++ {
			out[i] = arr[i] - arr[i-1]
		}
	}
	return out
}

// 按位置比较两个数组的元素，返回新数组：对应位置a的元素大于b时取a的值，否则取0
//
//	参数 a, b:待比较的两个数组，长度必须相同，否则会panic
//
// 返回值:
//
//	比较结果数组，长度和输入数组一致
//
// 注意:
//
//	仅当a[i] > b[i]时out[i] = a[i]，其余场景（小于、等于、NaN等）均为0
func whereGreater(a, b []float64) []float64 {
	out := make([]float64, len(a))
	for i := range a {
		if a[i] > b[i] {
			out[i] = a[i]
		}
	}
	return out
}
