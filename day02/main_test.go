package main

import "testing"

func Test_traverse(t *testing.T) {
	type args struct {
		program string
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{
			name: "Test Input 1",
			args: args{program: "obbvb"},
			want: 16,
		},
		{
			name: "Test Input 2",
			args: args{program: "roygbv"},
			want: 11,
		},
		{
			name: "Test Input 3",
			args: args{program: "vbgyor"},
			want: 30,
		},
		{
			name: "Test Input 4",
			args: args{program: "vvvvvv"},
			want: 35,
		},
		{
			name: "Test Input 5",
			args: args{program: rearrange("groovyyoyo")},
			want: 55,
		},
		{
			name: "Test Input 6",
			args: args{program: rearrange("roygbvroygbvroygbv")},
			want: 103,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := traverse(tt.args.program); got != tt.want {
				t.Errorf("traverse() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_rearrange(t *testing.T) {
	type args struct {
		program string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "Test 1",
			args: args{program: "vrvbvg"},
			want: "rvvvbg",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rearrange(tt.args.program); got != tt.want {
				t.Errorf("rearrange() = %v, want %v", got, tt.want)
			}
		})
	}
}
