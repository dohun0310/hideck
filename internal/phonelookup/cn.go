package phonelookup

func matchService(candidates ...string) (svc serviceNumber, ok bool) {
	best := 0
	for _, cand := range candidates {
		if cand == "" {
			continue
		}
		if item, found := cnServiceNumbers[cand]; found && len(cand) >= best {
			svc, ok, best = item, true, len(cand)
		}
	}
	return svc, ok
}

func matchCNMobile(national string) (string, bool) {
	if len(national) < 3 || national[0] != '1' {
		return "", false
	}
	return matchLongest(national, cnMobilePrefixes)
}

func matchCNArea(national string) (string, bool) {
	n := national
	if len(n) > 0 && n[0] != '0' {
		n = "0" + n
	}
	if len(n) < 3 {
		return "", false
	}
	return matchLongest(n, cnAreaCodes)
}

type serviceNumber struct {
	carrier string
}

var cnServiceNumbers = map[string]serviceNumber{
	"10086":  {carrier: "China Mobile"},
	"10085":  {carrier: "China Mobile"},
	"10080":  {carrier: "China Mobile"},
	"10010":  {carrier: "China Unicom"},
	"10011":  {carrier: "China Unicom"},
	"10016":  {carrier: "China Unicom"},
	"10015":  {carrier: "China Unicom"},
	"10000":  {carrier: "China Telecom"},
	"10001":  {carrier: "China Telecom"},
	"10099":  {carrier: "China Broadnet"},
	"118100": {carrier: "China Unicom"},
	"12580":  {carrier: "China Mobile"},
	"10050":  {carrier: "China Tietong"},
	"114":    {carrier: "Directory enquiries"},
	"116114": {carrier: "Directory enquiries"},
	"12306":  {carrier: "China Railway"},
	"12315":  {carrier: "Consumer complaints"},
	"12345":  {carrier: "Government services"},
	"12321":  {carrier: "Illegal content reporting"},
	"12329":  {carrier: "Housing provident fund"},
	"12333":  {carrier: "Social security"},
	"12320":  {carrier: "Public health"},
	"95588":  {carrier: "ICBC"},
	"95533":  {carrier: "China Construction Bank"},
	"95566":  {carrier: "Bank of China"},
	"95599":  {carrier: "Agricultural Bank of China"},
	"95559":  {carrier: "Bank of Communications"},
	"95555":  {carrier: "China Merchants Bank"},
	"95558":  {carrier: "China CITIC Bank"},
	"95568":  {carrier: "China Minsheng Bank"},
	"95561":  {carrier: "Industrial Bank"},
	"95595":  {carrier: "China Everbright Bank"},
	"95508":  {carrier: "China Guangfa Bank"},
	"95528":  {carrier: "SPD Bank"},
	"95577":  {carrier: "Hua Xia Bank"},
	"110":    {carrier: "Police"},
	"119":    {carrier: "Fire"},
	"120":    {carrier: "Ambulance"},
	"122":    {carrier: "Traffic accidents"},
	"12121":  {carrier: "Weather forecast"},
}

var cnMobilePrefixes = map[string]string{
	"134": "China Mobile", "135": "China Mobile", "136": "China Mobile", "137": "China Mobile", "138": "China Mobile", "139": "China Mobile",
	"147": "China Mobile", "148": "China Mobile",
	"150": "China Mobile", "151": "China Mobile", "152": "China Mobile", "157": "China Mobile", "158": "China Mobile", "159": "China Mobile",
	"165": "China Mobile",
	"172": "China Mobile", "178": "China Mobile",
	"182": "China Mobile", "183": "China Mobile", "184": "China Mobile", "187": "China Mobile", "188": "China Mobile",
	"195": "China Mobile", "197": "China Mobile", "198": "China Mobile",
	"1703": "China Mobile", "1705": "China Mobile", "1706": "China Mobile",
	"130": "China Unicom", "131": "China Unicom", "132": "China Unicom",
	"145": "China Unicom", "146": "China Unicom",
	"155": "China Unicom", "156": "China Unicom",
	"166": "China Unicom", "167": "China Unicom",
	"171": "China Unicom", "175": "China Unicom", "176": "China Unicom",
	"185": "China Unicom", "186": "China Unicom",
	"196":  "China Unicom",
	"1704": "China Unicom", "1707": "China Unicom", "1708": "China Unicom", "1709": "China Unicom",
	"133": "China Telecom", "149": "China Telecom", "153": "China Telecom",
	"162": "China Telecom", "173": "China Telecom", "174": "China Telecom", "177": "China Telecom",
	"180": "China Telecom", "181": "China Telecom", "189": "China Telecom",
	"190": "China Telecom", "191": "China Telecom", "193": "China Telecom", "199": "China Telecom",
	"1700": "China Telecom", "1701": "China Telecom", "1702": "China Telecom",
	"192": "China Broadnet",
}

var cnAreaCodes = map[string]string{
	"010":  "Beijing",
	"020":  "Guangzhou",
	"021":  "Shanghai",
	"022":  "Tianjin",
	"023":  "Chongqing",
	"024":  "Shenyang",
	"025":  "Nanjing",
	"027":  "Wuhan",
	"028":  "Chengdu",
	"029":  "Xi'an",
	"0311": "Shijiazhuang", "0315": "Tangshan",
	"0351": "Taiyuan",
	"0371": "Zhengzhou", "0379": "Luoyang",
	"0411": "Dalian",
	"0431": "Changchun",
	"0451": "Harbin",
	"0471": "Hohhot",
	"0512": "Suzhou", "0510": "Wuxi", "0516": "Xuzhou", "0519": "Changzhou", "0513": "Nantong",
	"0531": "Jinan", "0532": "Qingdao", "0535": "Yantai", "0536": "Weifang",
	"0551": "Hefei",
	"0571": "Hangzhou", "0574": "Ningbo", "0577": "Wenzhou", "0579": "Jinhua",
	"0591": "Fuzhou", "0592": "Xiamen",
	"0731": "Changsha",
	"0755": "Shenzhen", "0756": "Zhuhai", "0757": "Foshan", "0760": "Zhongshan", "0769": "Dongguan",
	"0771": "Nanning",
	"0791": "Nanchang",
	"0851": "Guiyang",
	"0871": "Kunming",
	"0891": "Lhasa",
	"0898": "Haikou",
	"0931": "Lanzhou",
	"0951": "Yinchuan",
	"0971": "Xining",
	"0991": "Urumqi",
}
