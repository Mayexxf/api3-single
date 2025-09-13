package dadata

// Response представляет ответ от Dadata
type Response struct {
	Suggestions []Suggestion `json:"suggestions"`
}

// Suggestion представляет отдельное предложение в ответе
type Suggestion struct {
	Value             string `json:"value"`
	UnrestrictedValue string `json:"unrestricted_value"`
	Data              Data   `json:"data"`
}

// Data содержит детальную информацию о субъекте
type Data struct {
	Citizenship   *string `json:"citizenship"`
	FIO           FIO     `json:"fio"`
	Source        *string `json:"source"`
	QC            *int    `json:"qc"`
	HID           string  `json:"hid"`
	Type          string  `json:"type"`
	State         State   `json:"state"`
	OPF           OPF     `json:"opf"`
	Name          Name    `json:"name"`
	INN           string  `json:"inn"`
	OGRN          string  `json:"ogrn"`
	OKPO          *string `json:"okpo"`
	OKATO         *string `json:"okato"`
	OKTMO         *string `json:"oktmo"`
	OKOGU         *string `json:"okogu"`
	OKFS          *string `json:"okfs"`
	OKVED         *string `json:"okved"`
	OKVEDs        *string `json:"okveds"`
	Authorities   *string `json:"authorities"`
	Documents     *string `json:"documents"`
	Licenses      *string `json:"licenses"`
	Finance       *string `json:"finance"`
	Address       Address `json:"address"`
	Phones        *string `json:"phones"`
	Emails        *string `json:"emails"`
	OGRNDate      int64   `json:"ogrn_date"`
	OKVEDType     string  `json:"okved_type"`
	EmployeeCount *int    `json:"employee_count"`
}

// FIO содержит информацию о фамилии, имени и отчестве
type FIO struct {
	Surname    string  `json:"surname"`
	Name       string  `json:"name"`
	Patronymic string  `json:"patronymic"`
	Gender     *string `json:"gender"`
	Source     *string `json:"source"`
	QC         *int    `json:"qc"`
}

// State содержит информацию о статусе субъекта
type State struct {
	Status           string  `json:"status"`
	Code             *string `json:"code"`
	ActualityDate    int64   `json:"actuality_date"`
	RegistrationDate int64   `json:"registration_date"`
	LiquidationDate  *int64  `json:"liquidation_date"`
}

// OPF содержит информацию об организационно-правовой форме
type OPF struct {
	Type  string `json:"type"`
	Code  string `json:"code"`
	Full  string `json:"full"`
	Short string `json:"short"`
}

// Name содержит различные формы названия субъекта
type Name struct {
	FullWithOPF  string  `json:"full_with_opf"`
	ShortWithOPF string  `json:"short_with_opf"`
	Latin        *string `json:"latin"`
	Full         string  `json:"full"`
	Short        *string `json:"short"`
}

// Address содержит информацию об адресе субъекта
type Address struct {
	Value             string      `json:"value"`
	UnrestrictedValue string      `json:"unrestricted_value"`
	Invalidity        *string     `json:"invalidity"`
	Data              AddressData `json:"data"`
}

// AddressData содержит детализированную информацию об адресе
type AddressData struct {
	PostalCode           string  `json:"postal_code"`
	Country              string  `json:"country"`
	CountryISOCode       string  `json:"country_iso_code"`
	FederalDistrict      string  `json:"federal_district"`
	RegionFiasID         string  `json:"region_fias_id"`
	RegionKLADRID        string  `json:"region_kladr_id"`
	RegionISOCode        string  `json:"region_iso_code"`
	RegionWithType       string  `json:"region_with_type"`
	RegionType           string  `json:"region_type"`
	RegionTypeFull       string  `json:"region_type_full"`
	Region               string  `json:"region"`
	CityFiasID           string  `json:"city_fias_id"`
	CityWithType         string  `json:"city_with_type"`
	CityType             string  `json:"city_type"`
	CityTypeFull         string  `json:"city_type_full"`
	City                 string  `json:"city"`
	CityDistrictFiasID   *string `json:"city_district_fias_id"`
	CityDistrictWithType *string `json:"city_district_with_type"`
	CityDistrictType     *string `json:"city_district_type"`
	CityDistrictTypeFull *string `json:"city_district_type_full"`
	CityDistrict         *string `json:"city_district"`
	FiasID               string  `json:"fias_id"`
	FiasCode             string  `json:"fias_code"`
	FiasLevel            string  `json:"fias_level"`
	FiasActualityState   string  `json:"fias_actuality_state"`
	GeonameID            string  `json:"geoname_id"`
	CapitalMarker        string  `json:"capital_marker"`
	OKATO                string  `json:"okato"`
	OKTMO                string  `json:"oktmo"`
	TaxOffice            string  `json:"tax_office"`
	TaxOfficeLegal       string  `json:"tax_office_legal"`
	Timezone             string  `json:"timezone"`
	GeoLat               string  `json:"geo_lat"`
	GeoLon               string  `json:"geo_lon"`
	QCGeo                *string `json:"qc_geo"`
}
