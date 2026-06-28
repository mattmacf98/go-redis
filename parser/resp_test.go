package parser

import (
	"bufio"
	"reflect"
	"strings"
	"testing"
)

func parse(s string) (Value, error) {
	return ReadValue(bufio.NewReader(strings.NewReader(s)))
}

func TestReadValue(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Value
		wantErr bool
	}{
		{
			name:  "simple string",
			input: "+OK\r\n",
			want:  Value{Type: TypeSimpleString, Str: "OK"},
		},
		{
			name:  "error",
			input: "-ERR unknown command\r\n",
			want:  Value{Type: TypeError, Str: "ERR unknown command"},
		},
		{
			name:  "integer",
			input: ":1000\r\n",
			want:  Value{Type: TypeInteger, Integer: 1000},
		},
		{
			name:  "bulk string",
			input: "$6\r\nfoobar\r\n",
			want:  Value{Type: TypeBulkString, Str: "foobar"},
		},
		{
			name:  "null bulk string",
			input: "$-1\r\n",
			want:  Value{Type: TypeBulkString, IsNull: true},
		},
		{
			name:  "array of bulk strings",
			input: "*2\r\n$3\r\nfoo\r\n$3\r\nbar\r\n",
			want: Value{
				Type: TypeArray,
				Array: []Value{
					{Type: TypeBulkString, Str: "foo"},
					{Type: TypeBulkString, Str: "bar"},
				},
			},
		},
		{
			name:  "null array",
			input: "*-1\r\n",
			want:  Value{Type: TypeArray, IsNull: true},
		},
		{
			name:  "ping command array",
			input: "*1\r\n$4\r\nPING\r\n",
			want: Value{
				Type: TypeArray,
				Array: []Value{
					{Type: TypeBulkString, Str: "PING"},
				},
			},
		},
		{
			name:  "nested array",
			input: "*2\r\n*1\r\n$3\r\nfoo\r\n:42\r\n",
			want: Value{
				Type: TypeArray,
				Array: []Value{
					{
						Type: TypeArray,
						Array: []Value{
							{Type: TypeBulkString, Str: "foo"},
						},
					},
					{Type: TypeInteger, Integer: 42},
				},
			},
		},
		{
			name:    "unknown type",
			input:   "?wat\r\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parse(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
