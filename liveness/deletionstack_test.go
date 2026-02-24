package liveness

import (
	"reflect"
	"testing"
)

func TestDeletionStack_Insert(t1 *testing.T) {
	type fields struct {
		livenessDeletionStack []*Register
		sorted                bool
	}
	type args struct {
		register *Register
	}
	tests := []struct {
		name   string
		fields fields
		args   args
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t1.Run(tt.name, func(t1 *testing.T) {
			t := &DeletionStack{
				livenessDeletionStack: tt.fields.livenessDeletionStack,
				sorted:                tt.fields.sorted,
			}
			t.Insert(tt.args.register)
		})
	}
}

func TestDeletionStack_RemoveNext(t1 *testing.T) {
	type fields struct {
		livenessDeletionStack []*Register
		sorted                bool
	}
	tests := []struct {
		name   string
		fields fields
		want   *Register
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t1.Run(tt.name, func(t1 *testing.T) {
			t := &DeletionStack{
				livenessDeletionStack: tt.fields.livenessDeletionStack,
				sorted:                tt.fields.sorted,
			}
			if got := t.RemoveNext(); !reflect.DeepEqual(got, tt.want) {
				t1.Errorf("RemoveNext() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewDeletionStack(t *testing.T) {
	tests := []struct {
		name string
		want *DeletionStack
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewDeletionStack(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewDeletionStack() = %v, want %v", got, tt.want)
			}
		})
	}
}
