package config

import (
	"testing"
)

func TestBehaviorSingleSession(t *testing.T) {
	behaviorDoc = behaviorDocument{
		Landing: landingBehavior{
			Edges: landingEdgeWeights{
				Bounce: 0, Stay: 0, Register: 1, Login: 0,
			},
		},
	}
	behaviorLoaded = true

	if !BehaviorSingleSession() {
		t.Fatal("register-only should be single session")
	}

	behaviorDoc.Landing.Edges = landingEdgeWeights{
		Bounce: 0.35, Stay: 0.20, Register: 0.25, Login: 0.20,
	}
	if BehaviorSingleSession() {
		t.Fatal("mixed edges should loop until duration")
	}
}

func TestRegisterVerificationMode(t *testing.T) {
	behaviorDoc.Register.Verification = "email"
	if RegisterVerificationMode() != "email" {
		t.Fatalf("got %q", RegisterVerificationMode())
	}
	behaviorDoc.Register.Verification = "phone"
	if RegisterVerificationMode() != "phone" {
		t.Fatalf("got %q", RegisterVerificationMode())
	}
	behaviorDoc.Register.Verification = ""
	if RegisterVerificationMode() != "full" {
		t.Fatalf("default got %q", RegisterVerificationMode())
	}
}

func TestLoginAfterSuccess(t *testing.T) {
	behaviorDoc.Login.AfterSuccess = "me"
	if LoginAfterSuccess() != "me" {
		t.Fatalf("got %q", LoginAfterSuccess())
	}
	behaviorDoc.Login.AfterSuccess = ""
	if LoginAfterSuccess() != "stop" {
		t.Fatalf("default got %q", LoginAfterSuccess())
	}
}