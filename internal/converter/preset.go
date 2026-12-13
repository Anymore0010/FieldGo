package converter

// NewCustomerSample is the small order table the app opens on first launch.
func NewCustomerSample() (*Table, error) {
	const csv = `订单号,客户姓名,联系电话,下单时间,金额,状态
A-240703,林知远,138 0013 8000,2024/07/03 14:22,"1,280.50",已支付
B-240705,陈嘉禾,139-1122-3344,2024/07/05 09:10,860.00,待支付
C-240707,周砚,137 2200 1188,2024-07-07,2340.00,已支付
D-240709,苏晚,136 8899 0011,2024年7月9日 18:45,待定,待支付
E-240712,何一鸣,135 6677 5522,2024/07/12 11:03,540.00,已退款
F-240715,沈青禾,134 4433 2211,待确认,"1,720.80",已支付
G-240718,罗屿,133 5566 7788,2024/07/18 08:40,980.00,待支付
H-240721,江叙,132 3344 5566,2024/07/21 16:55,"1,150.00",已支付
`
	t, err := LoadCSVBytes("客户订单_2024Q3.csv", "", []byte(csv))
	if err != nil {
		return nil, err
	}
	t.Format = FormatCSV
	return t, nil
}

// CustomerSampleRules demonstrates the transforms in the first screen.
func CustomerSampleRules() []Rule {
	return []Rule{
		{ID: "c1", Source: "订单号", Target: "订单号", Type: TypeText, Transform: TransformNone},
		{ID: "c2", Source: "客户姓名", Target: "客户姓名", Type: TypeText, Transform: TransformTrim},
		{ID: "c3", Source: "联系电话", Target: "手机号", Type: TypeText, Transform: TransformDigits},
		{ID: "c4", Source: "下单时间", Target: "下单日期", Type: TypeDate, Transform: TransformDate, Params: Params{DateFormat: "YYYY-MM-DD"}},
		{ID: "c5", Source: "金额", Target: "订单金额", Type: TypeNumber, Transform: TransformNumber},
		{ID: "c6", Source: "状态", Target: "状态码", Type: TypeText, Transform: TransformMap, Params: Params{Mapping: "已支付=PAID\n待支付=PENDING\n已退款=REFUNDED"}},
		{ID: "c7", Source: "", Target: "客户行 JSON", Type: TypeText, Transform: TransformJSON, Params: Params{JSONFields: []string{"订单号", "客户姓名", "下单时间"}, JSONIndent: 2}},
	}
}
