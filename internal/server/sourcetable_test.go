package server

import (
	"strings"
	"testing"
)

func TestMergeSourcetableWithNearest(t *testing.T) {
	upstream := "CAS;host;2101;caster;;0;USA;0;0;0.0.0.0;0;none\r\nSTR;BASE1;Base;CMRx;;2;GPS;;USA;40;-105;0;0;;;B;N;500;none\r\nENDSOURCETABLE\r\n"
	nearest := "STR;.NEAREST;Nearest Base Auto;CMRx;;2;GPS;;USA;0;0;1;0;NTRIP-Nearest;none;B;N;500;Auto"
	out := mergeSourcetableWithNearest(upstream, nearest)
	if !strings.Contains(out, "STR;BASE1;") {
		t.Fatal("missing upstream stream")
	}
	if !strings.Contains(out, "STR;.NEAREST;") {
		t.Fatal("missing .NEAREST stream")
	}
	if !strings.Contains(out, "ENDSOURCETABLE") {
		t.Fatal("missing end marker")
	}
}

func TestMergeReplacesExistingNearest(t *testing.T) {
	upstream := "STR;.NEAREST;old;RTCM 3;;0;GPS;;USA;0;0;0;0;;;B;N;0;none\r\nSTR;BASE1;Base;CMRx;;2;GPS;;USA;40;-105;0;0;;;B;N;500;none\r\nENDSOURCETABLE\r\n"
	nearest := "STR;.NEAREST;Nearest Base Auto;CMRx;;2;GPS;;USA;0;0;1;0;NTRIP-Nearest;none;B;N;500;Auto"
	out := mergeSourcetableWithNearest(upstream, nearest)
	if strings.Contains(out, "RTCM 3") {
		t.Fatal("old .NEAREST entry should be replaced")
	}
	if !strings.Contains(out, "Nearest Base Auto") {
		t.Fatal("new .NEAREST entry missing")
	}
}

func TestMergeRemovesLegacyNearestName(t *testing.T) {
	upstream := "STR;NEAREST;old;RTCM 3;;0;GPS;;USA;0;0;0;0;;;B;N;0;none\r\nENDSOURCETABLE\r\n"
	nearest := "STR;.NEAREST;Nearest Base Auto;CMRx;;2;GPS;;USA;0;0;1;0;NTRIP-Nearest;none;B;N;500;Auto"
	out := mergeSourcetableWithNearest(upstream, nearest)
	if strings.Contains(out, "STR;NEAREST;old") {
		t.Fatal("legacy NEAREST STR should be removed")
	}
	if !strings.Contains(out, "STR;.NEAREST;") {
		t.Fatal("missing .NEAREST")
	}
}

func TestIsVirtualNearestMount(t *testing.T) {
	if !isVirtualNearestMount(".NEAREST") {
		t.Fatal(".NEAREST")
	}
	if !isVirtualNearestMount("NEAREST") {
		t.Fatal("NEAREST")
	}
	if !isVirtualNearestMount("nearest") {
		t.Fatal("nearest case insensitive")
	}
	if isVirtualNearestMount("BASE1") {
		t.Fatal("BASE1")
	}
}

func TestIsSourcetablePath(t *testing.T) {
	if !isSourcetablePath("/") {
		t.Fatal("/")
	}
	if !isSourcetablePath("/?auth=1") {
		t.Fatal("/?auth=1")
	}
	if isSourcetablePath("/BASE1") {
		t.Fatal("/BASE1 is mountpoint")
	}
}

func TestSourcetableUpstreamPath(t *testing.T) {
	if got := sourcetableUpstreamPath("/", true); got != "/" {
		t.Fatalf("got %s", got)
	}
	if got := sourcetableUpstreamPath("/?auth=1&match=STR", true); got != "/" {
		t.Fatalf("got %s", got)
	}
	if got := sourcetableUpstreamPath("/?match=STR", true); got != "/" {
		t.Fatalf("got %s", got)
	}
}
