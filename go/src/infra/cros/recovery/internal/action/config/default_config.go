package config

func DefaultConfig() *Config {
	return &Config{
		plans: []*Plan{
			planCrosDutWithServo(),
		},
	}
}

func planCrosDutWithServo() *Plan {
	actions := []*Action{
		{
			Name:         "servo_host_info",
			Dependencies: []string{},
			NextActions:  []string{},
		},
		{
			Name: "servo_host_ping",
			Dependencies: []string{
				"servo_host_info",
			},
			NextActions: []string{},
		},
		{
			Name: "servo_host_ssh",
			Dependencies: []string{
				"servo_host_ping",
			},
			NextActions: []string{},
		},
		{
			Name: "servod_started",
			Dependencies: []string{
				"servo_host_ssh",
			},
			NextActions: []string{},
		},
		{
			Name: "servod_echo",
			Dependencies: []string{
				"servod_started",
			},
			NextActions: []string{},
		},
		{
			Name:         "dut_ping",
			Dependencies: []string{},
			NextActions:  []string{},
		},
		{
			Name: "dut_ssh",
			Dependencies: []string{
				"dut_ping",
			},
			NextActions: []string{},
		},
		{
			Name: "dut_os_version",
			Dependencies: []string{
				"dut_ping",
				"dut_ssh",
			},
			NextActions: []string{},
		},
	}
	return &Plan{
		Name: "plan_cros_dut_with_servo",
		Verifiers: []string{
			"servo_host_ssh",
			"servod_started",
			"servod_echo",
			"dut_ping",
			"dut_ssh",
			"dut_os_version",
		},
		Actions: actions,
	}
}
