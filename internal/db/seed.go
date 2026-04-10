package db

import (
	"time"

	"github.com/digitalinspect/cyber-nudge-plus/internal/models"
)

func SeedNISTCategories() {
	var count int64
	DB.Model(&models.NISTCategory{}).Count(&count)
	if count > 0 {
		return
	}

	categories := []models.NISTCategory{
		{Function: models.FunctionGovern, Code: "GV.OC", Name: "Organizational Context", Description: "The organizational context is understood."},
		{Function: models.FunctionGovern, Code: "GV.RM", Name: "Risk Management Strategy", Description: "Risk management strategy is established."},
		{Function: models.FunctionGovern, Code: "GV.RR", Name: "Roles, Responsibilities, and Authorities", Description: "Cybersecurity roles and responsibilities are established."},
		{Function: models.FunctionGovern, Code: "GV.PO", Name: "Policy", Description: "Cybersecurity policy is established."},
		{Function: models.FunctionGovern, Code: "GV.OV", Name: "Oversight", Description: "Cybersecurity risk management strategy outcomes are reviewed."},
		{Function: models.FunctionGovern, Code: "GV.SC", Name: "Cybersecurity Supply Chain Risk Management", Description: "Cybersecurity supply chain risk management is established."},

		{Function: models.FunctionIdentify, Code: "ID.AM", Name: "Asset Management", Description: "Assets are inventoried and managed."},
		{Function: models.FunctionIdentify, Code: "ID.RA", Name: "Risk Assessment", Description: "Risks are assessed."},
		{Function: models.FunctionIdentify, Code: "ID.IM", Name: "Improvement", Description: "Improvement processes are established."},

		{Function: models.FunctionProtect, Code: "PR.AA", Name: "Identity Management, Authentication, and Access Control", Description: "Access to assets is managed."},
		{Function: models.FunctionProtect, Code: "PR.AT", Name: "Awareness and Training", Description: "Personnel are provided with cybersecurity awareness and training."},
		{Function: models.FunctionProtect, Code: "PR.DS", Name: "Data Security", Description: "Data is managed consistent with risk strategy."},
		{Function: models.FunctionProtect, Code: "PR.PS", Name: "Platform Security", Description: "Platforms are secured."},
		{Function: models.FunctionProtect, Code: "PR.IR", Name: "Technology Infrastructure Resilience", Description: "Technology infrastructure is resilient."},

		{Function: models.FunctionDetect, Code: "DE.CM", Name: "Continuous Monitoring", Description: "Assets are monitored to find anomalies."},
		{Function: models.FunctionDetect, Code: "DE.AE", Name: "Adverse Event Analysis", Description: "Anomalies are detected and their potential impact is analyzed."},

		{Function: models.FunctionRespond, Code: "RS.RP", Name: "Response Planning", Description: "Response processes are executed and maintained."},
		{Function: models.FunctionRespond, Code: "RS.CO", Name: "Communications", Description: "Response activities are coordinated with internal and external stakeholders."},
		{Function: models.FunctionRespond, Code: "RS.AN", Name: "Analysis", Description: "Analysis is conducted to ensure effective response."},
		{Function: models.FunctionRespond, Code: "RS.MI", Name: "Mitigation", Description: "Activities are performed to prevent expansion of an event."},
		{Function: models.FunctionRespond, Code: "RS.IM", Name: "Improvement", Description: "Response activities are improved."},

		{Function: models.FunctionRecover, Code: "RC.RP", Name: "Recovery Planning", Description: "Recovery processes are executed and maintained."},
		{Function: models.FunctionRecover, Code: "RC.CO", Name: "Communications", Description: "Restoration activities are coordinated with internal and external parties."},
		{Function: models.FunctionRecover, Code: "RC.IM", Name: "Improvement", Description: "Recovery planning and processes are improved."},
	}

	for _, c := range categories {
		DB.Create(&c)
	}
}

func SeedNISTControls() {
	var count int64
	DB.Model(&models.Control{}).Count(&count)
	if count > 0 {
		return
	}

	var categories []models.NISTCategory
	DB.Find(&categories)

	catMap := make(map[string]uint)
	for _, c := range categories {
		catMap[c.Code] = c.ID
	}

	controls := []models.Control{
		// GOVERN
		{CategoryID: catMap["GV.OC"], Code: "GV.OC-01", Name: "Organizational Mission", Description: "The organizational mission is understood.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["GV.OC"], Code: "GV.OC-02", Name: "Internal and External Stakeholders", Description: "Internal and external stakeholders are identified.", Implementation: "Partially Implemented", MaturityScore: 2},
		{CategoryID: catMap["GV.RM"], Code: "GV.RM-01", Name: "Risk Management Objectives", Description: "Risk management objectives are established.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["GV.RM"], Code: "GV.RM-02", Name: "Risk Appetite", Description: "Risk appetite is established.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["GV.RR"], Code: "GV.RR-01", Name: "Cybersecurity Roles", Description: "Cybersecurity roles and responsibilities are established.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["GV.PO"], Code: "GV.PO-01", Name: "Policy for Managing Cybersecurity Risk", Description: "A cybersecurity risk management policy is established.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["GV.OV"], Code: "GV.OV-01", Name: "Cybersecurity Risk Management Strategy Review", Description: "Cybersecurity risk management strategy is reviewed.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["GV.SC"], Code: "GV.SC-01", Name: "Cybersecurity Supply Chain Risk Management", Description: "Supply chain risk management is established.", Implementation: "Not Started", MaturityScore: 0},

		// IDENTIFY
		{CategoryID: catMap["ID.AM"], Code: "ID.AM-01", Name: "Inventory", Description: "Assets are inventoried.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["ID.AM"], Code: "ID.AM-02", Name: "Asset Information", Description: "Asset information is maintained.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["ID.AM"], Code: "ID.AM-03", Name: "Asset Classification", Description: "Assets are prioritized based on classification.", Implementation: "Partially Implemented", MaturityScore: 2},
		{CategoryID: catMap["ID.RA"], Code: "ID.RA-01", Name: "Vulnerability Identification", Description: "Vulnerabilities are identified and documented.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["ID.RA"], Code: "ID.RA-02", Name: "Threat Identification", Description: "Threats are identified and documented.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["ID.RA"], Code: "ID.RA-03", Name: "Risk Assessment", Description: "Risk is assessed.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["ID.IM"], Code: "ID.IM-01", Name: "Improvement Processes", Description: "Improvement processes are implemented.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["ID.IM"], Code: "ID.IM-02", Name: "Cybersecurity Risk Strategy", Description: "Cybersecurity risk strategy is improved.", Implementation: "Partially Implemented", MaturityScore: 3},

		// PROTECT
		{CategoryID: catMap["PR.AA"], Code: "PR.AA-01", Name: "Identities and Credentials", Description: "Identities and credentials are managed.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["PR.AA"], Code: "PR.AA-02", Name: "Physical Access", Description: "Physical access to assets is managed.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["PR.AA"], Code: "PR.AA-03", Name: "Remote Access", Description: "Remote access is managed.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["PR.AA"], Code: "PR.AA-04", Name: "Access Permissions", Description: "Access permissions are managed.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["PR.AA"], Code: "PR.AA-05", Name: "Network Integrity", Description: "Network integrity is protected.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["PR.AT"], Code: "PR.AT-01", Name: "Awareness and Training", Description: "Personnel are provided with cybersecurity awareness and training.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["PR.DS"], Code: "PR.DS-01", Name: "Data Classification", Description: "Data are identified and classified.", Implementation: "Partially Implemented", MaturityScore: 2},
		{CategoryID: catMap["PR.DS"], Code: "PR.DS-02", Name: "Data-at-Rest", Description: "Data-at-rest are protected.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["PR.DS"], Code: "PR.DS-03", Name: "Data-in-Transit", Description: "Data-in-transit are protected.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["PR.PS"], Code: "PR.PS-01", Name: "Configuration Management", Description: "Configuration management is implemented.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["PR.PS"], Code: "PR.PS-02", Name: "Software Security", Description: "Software is maintained and updated.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["PR.PS"], Code: "PR.PS-03", Name: "Hardware Security", Description: "Hardware is maintained and updated.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["PR.IR"], Code: "PR.IR-01", Name: "Resilience Planning", Description: "Resilience planning is implemented.", Implementation: "Partially Implemented", MaturityScore: 2},
		{CategoryID: catMap["PR.IR"], Code: "PR.IR-02", Name: "Redundancy", Description: "Redundancy is implemented.", Implementation: "Partially Implemented", MaturityScore: 3},

		// DETECT
		{CategoryID: catMap["DE.CM"], Code: "DE.CM-01", Name: "Asset Monitoring", Description: "Assets are monitored to find anomalies.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["DE.CM"], Code: "DE.CM-02", Name: "Environment Monitoring", Description: "The environment is monitored to find anomalies.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["DE.CM"], Code: "DE.CM-03", Name: "Personnel Activity Monitoring", Description: "Personnel activity is monitored to find anomalies.", Implementation: "Not Started", MaturityScore: 0},
		{CategoryID: catMap["DE.AE"], Code: "DE.AE-01", Name: "Event Detection", Description: "Anomalies are detected and their potential impact is analyzed.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["DE.AE"], Code: "DE.AE-02", Name: "Event Analysis", Description: "Event analysis is conducted.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["DE.AE"], Code: "DE.AE-03", Name: "Event Reporting", Description: "Event detection information is reported.", Implementation: "Implemented", MaturityScore: 4},

		// RESPOND
		{CategoryID: catMap["RS.RP"], Code: "RS.RP-01", Name: "Response Plan", Description: "Response processes are executed and maintained.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["RS.CO"], Code: "RS.CO-01", Name: "Personnel Roles and Communications", Description: "Personnel know their roles and communication lines.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["RS.CO"], Code: "RS.CO-02", Name: "Incident Reporting", Description: "Incidents are reported.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["RS.CO"], Code: "RS.CO-03", Name: "Information Sharing", Description: "Information is shared with stakeholders.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["RS.AN"], Code: "RS.AN-01", Name: "Incident Analysis", Description: "Analysis is conducted to ensure effective response.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["RS.MI"], Code: "RS.MI-01", Name: "Incident Containment", Description: "Activities are performed to prevent expansion of an event.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["RS.MI"], Code: "RS.MI-02", Name: "Incident Remediation", Description: "Incidents are remediated.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["RS.IM"], Code: "RS.IM-01", Name: "Response Improvements", Description: "Response activities are improved.", Implementation: "Partially Implemented", MaturityScore: 3},

		// RECOVER
		{CategoryID: catMap["RC.RP"], Code: "RC.RP-01", Name: "Recovery Plan", Description: "Recovery processes are executed and maintained.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["RC.RP"], Code: "RC.RP-02", Name: "Recovery Objectives", Description: "Recovery objectives are established.", Implementation: "Implemented", MaturityScore: 4},
		{CategoryID: catMap["RC.CO"], Code: "RC.CO-01", Name: "Recovery Communications", Description: "Restoration activities are coordinated.", Implementation: "Partially Implemented", MaturityScore: 3},
		{CategoryID: catMap["RC.CO"], Code: "RC.CO-02", Name: "Public Relations", Description: "Public relations are managed during recovery.", Implementation: "Partially Implemented", MaturityScore: 2},
		{CategoryID: catMap["RC.CO"], Code: "RC.CO-03", Name: "Reputation Repair", Description: "Reputation is repaired after an incident.", Implementation: "Not Started", MaturityScore: 0},
		{CategoryID: catMap["RC.IM"], Code: "RC.IM-01", Name: "Recovery Improvements", Description: "Recovery planning and processes are improved.", Implementation: "Partially Implemented", MaturityScore: 3},
	}

	for _, c := range controls {
		DB.Create(&c)
	}
}

func SeedPolicies() {
	var count int64
	DB.Model(&models.Policy{}).Count(&count)
	if count > 0 {
		return
	}

	policies := []models.Policy{
		{
			Title:         "Information Security Policy",
			Version:       "1.0",
			Content:       "This policy establishes the framework for information security management within the organization...",
			Category:      "Governance",
			Status:        "Active",
			EffectiveDate: ptrTime(time.Now().AddDate(0, -3, 0)),
			ReviewDate:    ptrTime(time.Now().AddDate(0, 9, 0)),
		},
		{
			Title:         "Acceptable Use Policy",
			Version:       "1.0",
			Content:       "This policy defines the acceptable use of organization information systems and resources...",
			Category:      "Access Control",
			Status:        "Active",
			EffectiveDate: ptrTime(time.Now().AddDate(0, -6, 0)),
			ReviewDate:    ptrTime(time.Now().AddDate(0, 6, 0)),
		},
		{
			Title:         "Incident Response Policy",
			Version:       "1.0",
			Content:       "This policy establishes the framework for responding to security incidents...",
			Category:      "Incident Response",
			Status:        "Active",
			EffectiveDate: ptrTime(time.Now().AddDate(0, -1, 0)),
			ReviewDate:    ptrTime(time.Now().AddDate(0, 11, 0)),
		},
		{
			Title:         "Data Classification and Handling Policy",
			Version:       "1.0",
			Content:       "This policy defines how data is classified and handled within the organization...",
			Category:      "Data Security",
			Status:        "Draft",
			EffectiveDate: nil,
			ReviewDate:    nil,
		},
	}

	for _, p := range policies {
		DB.Create(&p)
	}
}

func SeedBackups() {
	var count int64
	DB.Model(&models.Backup{}).Count(&count)
	if count > 0 {
		return
	}

	var assets []models.Asset
	DB.Find(&assets)

	assetMap := make(map[string]uint)
	for _, a := range assets {
		assetMap[a.Name] = a.ID
	}

	backups := []models.Backup{
		{
			Name:             "PROD-WEB-01 Daily",
			AssetID:          uintPtr(assetMap["PROD-WEB-01"]),
			Type:             "Incremental",
			Frequency:        "Daily",
			LastVerifiedAt:   ptrTime(time.Now().AddDate(0, 0, -2)),
			LastSuccessfulAt: ptrTime(time.Now().AddDate(0, 0, -1)),
			Status:           "Healthy",
			RetentionDays:    30,
			Location:         "Cloud",
		},
		{
			Name:             "AUTH-SVC-EU Weekly",
			AssetID:          uintPtr(assetMap["AUTH-SVC-EU"]),
			Type:             "Full",
			Frequency:        "Weekly",
			LastVerifiedAt:   ptrTime(time.Now().AddDate(0, 0, -5)),
			LastSuccessfulAt: ptrTime(time.Now().AddDate(0, 0, -4)),
			Status:           "Warning",
			RetentionDays:    90,
			Location:         "Hybrid",
		},
		{
			Name:             "ANALYST-LT-01 Daily",
			AssetID:          uintPtr(assetMap["ANALYST-LT-01"]),
			Type:             "Full",
			Frequency:        "Daily",
			LastVerifiedAt:   ptrTime(time.Now().AddDate(0, 0, -10)),
			LastSuccessfulAt: ptrTime(time.Now().AddDate(0, 0, -1)),
			Status:           "Healthy",
			RetentionDays:    14,
			Location:         "Cloud",
		},
	}

	for _, b := range backups {
		DB.Create(&b)
	}
}

func SeedNudgeCampaigns() {
	var count int64
	DB.Model(&models.NudgeCampaign{}).Count(&count)
	if count > 0 {
		return
	}

	campaigns := []models.NudgeCampaign{
		{
			Name:             "Security Pledge 2024",
			Type:             models.NudgeCommitment,
			Title:            "Take the Security Pledge",
			Message:          "Commit to following our security best practices. Your actions keep our organization safe.",
			TriggerCondition: "onboarding",
			DeliveryChannel:  "in-app",
			Active:           true,
			Frequency:        "once",
			TargetRole:       "all",
		},
		{
			Name:             "MFA Enrollment Reminder",
			Type:             models.NudgeFriction,
			Title:            "Enable Multi-Factor Authentication",
			Message:          "Adding an extra layer of security takes just 2 minutes. Enable MFA now.",
			TriggerCondition: "mfa_not_enabled",
			DeliveryChannel:  "in-app",
			Active:           true,
			Frequency:        "weekly",
			TargetRole:       "all",
		},
		{
			Name:             "Team Security Score",
			Type:             models.NudgeSocialProof,
			Title:            "How Does Your Team Compare?",
			Message:          "85% of your department has completed security training. Help us reach 100%!",
			TriggerCondition: "training_incomplete",
			DeliveryChannel:  "email",
			Active:           true,
			Frequency:        "weekly",
			TargetRole:       "all",
		},
		{
			Name:             "Phishing Simulation Feedback",
			Type:             models.NudgeFeedback,
			Title:            "Great Catch!",
			Message:          "You correctly identified the last phishing simulation. Keep up the excellent security awareness!",
			TriggerCondition: "phishing_passed",
			DeliveryChannel:  "in-app",
			Active:           true,
			Frequency:        "once",
			TargetRole:       "all",
		},
	}

	for _, n := range campaigns {
		DB.Create(&n)
	}
}

func SeedFrameworkMappings() {
	var count int64
	DB.Model(&models.FrameworkMapping{}).Count(&count)
	if count > 0 {
		return
	}

	var controls []models.Control
	DB.Find(&controls)

	controlMap := make(map[string]uint)
	for _, c := range controls {
		controlMap[c.Code] = c.ID
	}

	mappings := []models.FrameworkMapping{
		// ISO 27001 mappings (sample)
		{ControlID: controlMap["GV.PO-01"], Framework: "ISO 27001", FrameworkControl: "A.5.1.1"},
		{ControlID: controlMap["GV.RR-01"], Framework: "ISO 27001", FrameworkControl: "A.6.1.1"},
		{ControlID: controlMap["ID.AM-01"], Framework: "ISO 27001", FrameworkControl: "A.8.1.1"},
		{ControlID: controlMap["ID.AM-02"], Framework: "ISO 27001", FrameworkControl: "A.8.1.2"},
		{ControlID: controlMap["PR.AA-01"], Framework: "ISO 27001", FrameworkControl: "A.9.1.1"},
		{ControlID: controlMap["PR.AA-04"], Framework: "ISO 27001", FrameworkControl: "A.9.1.2"},
		{ControlID: controlMap["PR.DS-01"], Framework: "ISO 27001", FrameworkControl: "A.8.2.1"},
		{ControlID: controlMap["PR.DS-02"], Framework: "ISO 27001", FrameworkControl: "A.10.1.1"},
		{ControlID: controlMap["PR.PS-01"], Framework: "ISO 27001", FrameworkControl: "A.12.1.1"},
		{ControlID: controlMap["PR.PS-02"], Framework: "ISO 27001", FrameworkControl: "A.12.6.1"},
		{ControlID: controlMap["DE.CM-01"], Framework: "ISO 27001", FrameworkControl: "A.12.4.1"},
		{ControlID: controlMap["DE.AE-01"], Framework: "ISO 27001", FrameworkControl: "A.16.1.1"},
		{ControlID: controlMap["RS.RP-01"], Framework: "ISO 27001", FrameworkControl: "A.16.1.2"},
		{ControlID: controlMap["RC.RP-01"], Framework: "ISO 27001", FrameworkControl: "A.17.1.1"},
		{ControlID: controlMap["RC.RP-02"], Framework: "ISO 27001", FrameworkControl: "A.17.1.2"},

		// CIS Controls mappings (sample)
		{ControlID: controlMap["ID.AM-01"], Framework: "CIS Controls", FrameworkControl: "CIS 1"},
		{ControlID: controlMap["ID.AM-02"], Framework: "CIS Controls", FrameworkControl: "CIS 1.1"},
		{ControlID: controlMap["PR.AA-01"], Framework: "CIS Controls", FrameworkControl: "CIS 5"},
		{ControlID: controlMap["PR.AA-04"], Framework: "CIS Controls", FrameworkControl: "CIS 6"},
		{ControlID: controlMap["PR.DS-02"], Framework: "CIS Controls", FrameworkControl: "CIS 3"},
		{ControlID: controlMap["PR.PS-01"], Framework: "CIS Controls", FrameworkControl: "CIS 4"},
		{ControlID: controlMap["PR.PS-02"], Framework: "CIS Controls", FrameworkControl: "CIS 7"},
		{ControlID: controlMap["DE.CM-01"], Framework: "CIS Controls", FrameworkControl: "CIS 8"},
		{ControlID: controlMap["DE.AE-01"], Framework: "CIS Controls", FrameworkControl: "CIS 8.5"},
		{ControlID: controlMap["RS.RP-01"], Framework: "CIS Controls", FrameworkControl: "CIS 17"},
		{ControlID: controlMap["RC.RP-01"], Framework: "CIS Controls", FrameworkControl: "CIS 11"},
	}

	for _, m := range mappings {
		if m.ControlID != 0 {
			DB.Create(&m)
		}
	}
}

func ptrTime(t time.Time) *time.Time {
	return &t
}

func uintPtr(u uint) *uint {
	return &u
}
