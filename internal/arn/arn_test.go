package arn

import "testing"

func TestParseFullARN(t *testing.T) {
	a, err := Parse("arn:aws:s3:us-east-1:123456789012:team-data/reports/q1.csv")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if a.Partition != "aws" || a.Service != "s3" || a.Region != "us-east-1" {
		t.Fatalf("unexpected segments: %+v", a)
	}
	if a.Account != "123456789012" {
		t.Fatalf("account = %q", a.Account)
	}
	if a.Resource != "team-data/reports/q1.csv" {
		t.Fatalf("resource = %q", a.Resource)
	}
}

func TestParseEmptyRegionAndAccount(t *testing.T) {
	a, err := Parse("arn:aws:s3:::demo/key")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if a.Region != "" || a.Account != "" {
		t.Fatalf("region/account = %q/%q", a.Region, a.Account)
	}
	if a.Resource != "demo/key" {
		t.Fatalf("resource = %q", a.Resource)
	}
}

func TestParseRejectsNonARN(t *testing.T) {
	if _, err := Parse("s3:GetObject"); err == nil {
		t.Fatal("expected error for non-arn value")
	}
}

func TestResourcePartsValid(t *testing.T) {
	a, err := ResourceParts("arn:aws:iam::123456789012:role/app-deployer")
	if err != nil {
		t.Fatalf("ResourceParts: %v", err)
	}
	if a.Service != "iam" || a.Account != "123456789012" {
		t.Fatalf("unexpected segments: %+v", a)
	}
	if a.Resource != "role/app-deployer" {
		t.Fatalf("resource = %q", a.Resource)
	}
}

func TestResourcePartsRejectsWrongSegmentCount(t *testing.T) {
	if _, err := ResourceParts("arn:aws:s3"); err == nil {
		t.Fatal("expected error for a three-segment value")
	}
}
