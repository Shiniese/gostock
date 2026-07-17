/// 原地清理浮点数组中的 NaN（非数字）值，将所有 NaN 替换为 0
///
/// 参数:
///
///     arr: 待处理的浮点型切片，会直接修改原切片的内容
pub fn clean_nan(arr: &mut [f64]) {
    for v in arr.iter_mut() {
        if v.is_nan() {
            *v = 0.0;
        }
    }
}

/// 原地清理浮点数组中的 Inf（无穷大）值，将正无穷、负无穷都替换为 0
///
/// 参数:
///
///     arr: 待处理的浮点型切片，会直接修改原切片的内容
pub fn clean_inf(arr: &mut [f64]) {
    for v in arr.iter_mut() {
        if v.is_infinite() {
            *v = 0.0;
        }
    }
}

/// 将数组向右偏移 n 个位置，左侧空出的位置用 fill 值填充，返回新数组，原数组不受影响
///
/// 参数:
///
///     arr: 原始数组
///     n: 偏移量，必须为非负整数，偏移 n 位后原数组最后 n 个元素会被丢弃
///     fill: 左侧填充值
///
/// 返回值:
///
///     偏移后的新数组，长度和原数组一致
///
/// 注意:
///
///     若 n >= 数组长度，返回的数组所有元素都为 fill 值
pub fn shift(arr: &[f64], n: usize, fill: f64) -> Vec<f64> {
    let mut out = vec![fill; arr.len()];
    if n < arr.len() {
        out[n..].copy_from_slice(&arr[..arr.len() - n]);
    }
    out
}

/// 安全获取数组中指定索引偏移前的元素，避免索引越界
///
/// 参数:
///
///     arr: 目标数组
///     i: 当前索引
///     shift: 向前偏移的位数（非负整数），比如 shift=1 表示取 i 的前 1 位元素
///
/// 返回值:
///
///     若 i >= shift，返回 arr[i - shift]，否则返回 0
///
/// 适用于时序指标计算中需要访问历史数据、避免数组下标越界的场景
pub fn safe_shift(arr: &[f64], i: usize, shift: usize) -> f64 {
    if i >= shift { arr[i - shift] } else { 0.0 }
}

/// 计算数组的一阶差分（相邻元素的差值），返回新数组，原数组不受影响
///
/// 参数:
///
///     arr: 原始数组
///
/// 返回值:
///
///     差分结果数组，长度和原数组一致：第一个元素固定为 0，从第二个元素开始为 arr[i] - arr[i-1]
///
/// 注意:
///
///     若输入数组为空，返回空数组
pub fn diff(arr: &[f64]) -> Vec<f64> {
    let mut out = vec![0.0; arr.len()];
    for i in 1..arr.len() {
        out[i] = arr[i] - arr[i - 1];
    }
    out
}

/// 按位置比较两个数组的元素，返回新数组：对应位置 a 的元素大于 b 时取 a 的值，否则取 0
///
/// 参数:
///
///     a, b: 待比较的两个数组，长度必须相同，否则会 panic
///
/// 返回值:
///
///     比较结果数组，长度和输入数组一致
///
/// 注意:
///
///     仅当 a[i] > b[i] 时 out[i] = a[i]，其余场景（小于、等于、NaN 等）均为 0
pub fn where_greater(a: &[f64], b: &[f64]) -> Vec<f64> {
    assert_eq!(a.len(), b.len(), "两个数组长度必须相同");
    let mut out = vec![0.0; a.len()];
    for i in 0..a.len() {
        if a[i] > b[i] {
            out[i] = a[i];
        }
    }
    out
}

// ================= kand 缺失功能的补充实现 =================
/// 滚动求和 (kand 中没有直接的 sum，这里用滑动窗口实现)
pub fn rolling_sum(arr: &[f64], period: usize) -> Vec<f64> {
    let len = arr.len();
    let mut out = vec![f64::NAN; len];
    if len < period || period == 0 {
        return out;
    }
    let mut current_sum = 0.0;
    for i in 0..period {
        current_sum += arr[i];
    }
    out[period - 1] = current_sum;
    for i in period..len {
        current_sum += arr[i] - arr[i - period];
        out[i] = current_sum;
    }
    out
}

/// 滚动最小值
pub fn rolling_min(arr: &[f64], period: usize) -> Vec<f64> {
    let len = arr.len();
    let mut out = vec![f64::NAN; len];
    if len < period || period == 0 {
        return out;
    }
    for i in (period - 1)..len {
        let mut min = f64::INFINITY;
        for j in (i - period + 1)..=i {
            if arr[j] < min {
                min = arr[j];
            }
        }
        out[i] = min;
    }
    out
}

/// 滚动最大值
pub fn rolling_max(arr: &[f64], period: usize) -> Vec<f64> {
    let len = arr.len();
    let mut out = vec![f64::NAN; len];
    if len < period || period == 0 {
        return out;
    }
    for i in (period - 1)..len {
        let mut max = f64::NEG_INFINITY;
        for j in (i - period + 1)..=i {
            if arr[j] > max {
                max = arr[j];
            }
        }
        out[i] = max;
    }
    out
}
