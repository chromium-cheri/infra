package shivas

// Machine can receive 'shivas get machine -json'
type Machine []struct {
	ChromeBrowserMachine struct {
		ChromePlatform   string `json:"chromePlatform"`
		DeploymentTicket string `json:"deploymentTicket"`
		Description      string `json:"description"`
		DisplayName      string `json:"displayName"`
		DracObject       struct {
			DisplayName     string `json:"displayName"`
			MacAddress      string `json:"macAddress"`
			Machine         string `json:"machine"`
			Name            string `json:"name"`
			Password        string `json:"password"`
			Rack            string `json:"rack"`
			ResourceState   string `json:"resourceState"`
			SwitchInterface struct {
				PortName string `json:"portName"`
				Switch   string `json:"switch"`
			} `json:"switchInterface"`
			Tags       []interface{} `json:"tags"`
			UpdateTime string        `json:"updateTime"`
			Zone       string        `json:"zone"`
		} `json:"dracObject"`
		KvmInterface struct {
			Kvm      string `json:"kvm"`
			PortName string `json:"portName"`
		} `json:"kvmInterface"`
		NicObjects []struct {
			MacAddress      string `json:"macAddress"`
			Machine         string `json:"machine"`
			Name            string `json:"name"`
			Rack            string `json:"rack"`
			ResourceState   string `json:"resourceState"`
			SwitchInterface struct {
				PortName string `json:"portName"`
				Switch   string `json:"switch"`
			} `json:"switchInterface"`
			Tags       []interface{} `json:"tags"`
			UpdateTime string        `json:"updateTime"`
			Zone       string        `json:"zone"`
		} `json:"nicObjects"`
		RpmInterface struct {
			PortName string `json:"portName"`
			Rpm      string `json:"rpm"`
		} `json:"rpmInterface"`
	} `json:"chromeBrowserMachine"`
	Location struct {
		Aisle       string `json:"aisle"`
		BarcodeName string `json:"barcodeName"`
		Position    string `json:"position"`
		Rack        string `json:"rack"`
		RackNumber  string `json:"rackNumber"`
		Row         string `json:"row"`
		Shelf       string `json:"shelf"`
		Zone        string `json:"zone"`
	} `json:"location"`
	Name          string   `json:"name"`
	Realm         string   `json:"realm"`
	ResourceState string   `json:"resourceState"`
	SerialNumber  string   `json:"serialNumber"`
	Tags          []string `json:"tags"`
	UpdateTime    string   `json:"updateTime"`
}

// Host can receive 'shivas get host -json'
type Host []struct {
	ChromeBrowserMachineLse struct {
		OsVersion struct {
			Description string `json:"description"`
			Image       string `json:"image"`
			Value       string `json:"value"`
		} `json:"osVersion"`
		VirtualDatacenter string        `json:"virtualDatacenter"`
		VMCapacity        int64         `json:"vmCapacity"`
		Vms               []interface{} `json:"vms"`
	} `json:"chromeBrowserMachineLse"`
	DeploymentTicket    string   `json:"deploymentTicket"`
	Description         string   `json:"description"`
	Hostname            string   `json:"hostname"`
	IP                  string   `json:"ip"`
	MachineLsePrototype string   `json:"machineLsePrototype"`
	Machines            []string `json:"machines"`
	Manufacturer        string   `json:"manufacturer"`
	Name                string   `json:"name"`
	Nic                 string   `json:"nic"`
	Rack                string   `json:"rack"`
	ResourceState       string   `json:"resourceState"`
	Tags                []string `json:"tags"`
	UpdateTime          string   `json:"updateTime"`
	Vlan                string   `json:"vlan"`
	Zone                string   `json:"zone"`
}

// KVM can receive 'shivas get kvm -json'
type KVM []struct {
	CapacityPort   int64         `json:"capacityPort"`
	ChromePlatform string        `json:"chromePlatform"`
	Description    string        `json:"description"`
	MacAddress     string        `json:"macAddress"`
	Name           string        `json:"name"`
	Rack           string        `json:"rack"`
	ResourceState  string        `json:"resourceState"`
	Tags           []interface{} `json:"tags"`
	UpdateTime     string        `json:"updateTime"`
	Zone           string        `json:"zone"`
}

// Switch can receive 'shivas get switch -json'
type Switch []struct {
	CapacityPort  int64         `json:"capacityPort"`
	Description   string        `json:"description"`
	Name          string        `json:"name"`
	Rack          string        `json:"rack"`
	ResourceState string        `json:"resourceState"`
	Tags          []interface{} `json:"tags"`
	UpdateTime    string        `json:"updateTime"`
	Zone          string        `json:"zone"`
}

// Drac can receive 'shivas get drac -json'
type Drac []struct {
	DisplayName     string `json:"displayName"`
	MacAddress      string `json:"macAddress"`
	Machine         string `json:"machine"`
	Name            string `json:"name"`
	Password        string `json:"password"`
	Rack            string `json:"rack"`
	ResourceState   string `json:"resourceState"`
	SwitchInterface struct {
		PortName string `json:"portName"`
		Switch   string `json:"switch"`
	} `json:"switchInterface"`
	Tags       []interface{} `json:"tags"`
	UpdateTime string        `json:"updateTime"`
	Zone       string        `json:"zone"`
}

// Nic can receive 'shivas get nic -json'
type Nic []struct {
	MacAddress      string `json:"macAddress"`
	Machine         string `json:"machine"`
	Name            string `json:"name"`
	Rack            string `json:"rack"`
	ResourceState   string `json:"resourceState"`
	SwitchInterface struct {
		PortName string `json:"portName"`
		Switch   string `json:"switch"`
	} `json:"switchInterface"`
	Tags       []string `json:"tags"`
	UpdateTime string   `json:"updateTime"`
	Zone       string   `json:"zone"`
}

// VM can receive 'shivas get vm -json'
type VM []struct {
	DeploymentTicket string `json:"deploymentTicket"`
	Description      string `json:"description"`
	Hostname         string `json:"hostname"`
	IP               string `json:"ip"`
	MacAddress       string `json:"macAddress"`
	MachineLseID     string `json:"machineLseId"`
	Name             string `json:"name"`
	OsVersion        struct {
		Description string `json:"description"`
		Image       string `json:"image"`
		Value       string `json:"value"`
	} `json:"osVersion"`
	ResourceState string   `json:"resourceState"`
	Tags          []string `json:"tags"`
	UpdateTime    string   `json:"updateTime"`
	Vlan          string   `json:"vlan"`
	Zone          string   `json:"zone"`
}

// VMSlots can receive 'shivas get vm-slots -json'
type VMSlots []struct {
	ChromeBrowserMachineLse struct {
		OsVersion struct {
			Description string `json:"description"`
			Image       string `json:"image"`
			Value       string `json:"value"`
		} `json:"osVersion"`
		VirtualDatacenter string        `json:"virtualDatacenter"`
		VMCapacity        int64         `json:"vmCapacity"`
		Vms               []interface{} `json:"vms"`
	} `json:"chromeBrowserMachineLse"`
	DeploymentTicket    string   `json:"deploymentTicket"`
	Description         string   `json:"description"`
	Hostname            string   `json:"hostname"`
	IP                  string   `json:"ip"`
	MachineLsePrototype string   `json:"machineLsePrototype"`
	Machines            []string `json:"machines"`
	Manufacturer        string   `json:"manufacturer"`
	Name                string   `json:"name"`
	Nic                 string   `json:"nic"`
	Rack                string   `json:"rack"`
	ResourceState       string   `json:"resourceState"`
	Tags                []string `json:"tags"`
	UpdateTime          string   `json:"updateTime"`
	Vlan                string   `json:"vlan"`
	Zone                string   `json:"zone"`
}

// Rack can receive 'shivas get rack -json'
type Rack []struct {
	CapacityRu        int64 `json:"capacityRu"`
	ChromeBrowserRack struct {
		KvmObjects    []interface{} `json:"kvmObjects"`
		RpmObjects    []interface{} `json:"rpmObjects"`
		SwitchObjects []interface{} `json:"switchObjects"`
	} `json:"chromeBrowserRack"`
	Description string `json:"description"`
	Location    struct {
		Aisle       string `json:"aisle"`
		BarcodeName string `json:"barcodeName"`
		Position    string `json:"position"`
		Rack        string `json:"rack"`
		RackNumber  string `json:"rackNumber"`
		Row         string `json:"row"`
		Shelf       string `json:"shelf"`
		Zone        string `json:"zone"`
	} `json:"location"`
	Name          string        `json:"name"`
	Realm         string        `json:"realm"`
	ResourceState string        `json:"resourceState"`
	Tags          []interface{} `json:"tags"`
	UpdateTime    string        `json:"updateTime"`
}

// MachinePrototype can receive 'shivas get machine-prototype -json'
type MachinePrototype []struct {
	Name                   string `json:"name"`
	OccupiedCapacityRu     int64  `json:"occupiedCapacityRu"`
	PeripheralRequirements []struct {
		Max            int64  `json:"max"`
		Min            int64  `json:"min"`
		PeripheralType string `json:"peripheralType"`
	} `json:"peripheralRequirements"`
	Tags                []string `json:"tags"`
	UpdateTime          string   `json:"updateTime"`
	VirtualRequirements []struct {
		Max         int64  `json:"max"`
		Min         int64  `json:"min"`
		VirtualType string `json:"virtualType"`
	} `json:"virtualRequirements"`
}

// RackPrototype can receive 'shivas get rack-prototype -json'
type RackPrototype []struct {
	Name                   string `json:"name"`
	PeripheralRequirements []struct {
		Max            int64  `json:"max"`
		Min            int64  `json:"min"`
		PeripheralType string `json:"peripheralType"`
	} `json:"peripheralRequirements"`
	Tags       []string `json:"tags"`
	UpdateTime string   `json:"updateTime"`
}

// Platform can receive 'shivas get platform -json'
type Platform []struct {
	Description  string        `json:"description"`
	Manufacturer string        `json:"manufacturer"`
	Name         string        `json:"name"`
	Tags         []interface{} `json:"tags"`
	UpdateTime   string        `json:"updateTime"`
}

// Vlan can receive 'shivas get vlan -json'
type Vlan []struct {
	CapacityIP       int64         `json:"capacityIp"`
	Description      string        `json:"description"`
	FreeEndIpv4Str   string        `json:"freeEndIpv4Str"`
	FreeStartIpv4Str string        `json:"freeStartIpv4Str"`
	Name             string        `json:"name"`
	Realm            string        `json:"realm"`
	ReservedIps      []string      `json:"reservedIps"`
	ResourceState    string        `json:"resourceState"`
	UpdateTime       string        `json:"updateTime"`
	VlanAddress      string        `json:"vlanAddress"`
	VlanNumber       string        `json:"vlanNumber"`
	Zones            []interface{} `json:"zones"`
}

// States can receive 'shivas get states -json'
type States []struct {
	Description string `json:"Description"`
	EnumName    string `json:"EnumName"`
	Name        string `json:"Name"`
}

// Zones can receive 'shivas get zones -json'
type Zones []struct {
	Department string `json:"Department"`
	EnumName   string `json:"EnumName"`
	Name       string `json:"Name"`
}
