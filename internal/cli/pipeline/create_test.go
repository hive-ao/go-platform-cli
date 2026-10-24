// @author Seok Kyun. Choi.
// @since 2026-10-20
package pipeline

import (
	"testing"
)

func TestBuildCreatePipelineOptions(t *testing.T) {
	tests := []struct {
		name     string
		ref      string
		vars     []string
		wantErr  bool
		wantVars map[string]string
	}{
		{name: "ref만", ref: "develop"},
		{name: "ref 누락은 에러", ref: "", wantErr: true},
		{name: "공백 ref는 에러", ref: "  ", wantErr: true},
		{name: "변수 여럿", ref: "main", vars: []string{"A=1", "B=x"}, wantVars: map[string]string{"A": "1", "B": "x"}},
		{name: "값에 = 포함", ref: "main", vars: []string{"URL=a=b,c"}, wantVars: map[string]string{"URL": "a=b,c"}},
		{name: "빈 값 허용", ref: "main", vars: []string{"EMPTY="}, wantVars: map[string]string{"EMPTY": ""}},
		{name: "= 없음은 에러", ref: "main", vars: []string{"NOEQ"}, wantErr: true},
		{name: "빈 키는 에러", ref: "main", vars: []string{"=v"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts, err := buildCreatePipelineOptions(tt.ref, tt.vars)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("에러를 기대했지만 nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("예기치 않은 에러: %v", err)
			}
			if opts.Ref == nil || *opts.Ref != tt.ref {
				t.Errorf("Ref = %v, want %q", opts.Ref, tt.ref)
			}
			if tt.wantVars == nil {
				if opts.Variables != nil {
					t.Errorf("Variables = %v, want nil", opts.Variables)
				}
				return
			}
			if opts.Variables == nil || len(*opts.Variables) != len(tt.wantVars) {
				t.Fatalf("Variables 개수가 다르다: %v, want %v", opts.Variables, tt.wantVars)
			}
			for _, v := range *opts.Variables {
				if want, ok := tt.wantVars[*v.Key]; !ok || *v.Value != want {
					t.Errorf("변수 %s=%s, want %q", *v.Key, *v.Value, want)
				}
			}
		})
	}
}
