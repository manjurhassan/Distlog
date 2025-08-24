package log

import (
	"io"
	"os"
	"testing"

	log_v1 "commitlogit/src/api/v1"
	"commitlogit/src/config"
	"commitlogit/src/log"
	"commitlogit/src/store"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestLogService(t *testing.T) {
	for scenario, fn := range map[string]func(t *testing.T, log *log.Log){
		"append and read a record succeeds": testAppendRead,
		"offset out of range":               testOutOfRangeError,
		"init with existing segments":       testInitExistingSegments,
		"reader":                            testReader,
		"truncate":                          testTruncate,
	} {
		t.Run(scenario, func(t *testing.T) {
			dir, err := os.MkdirTemp("", "store-test")
			require.NoError(t, err)
			defer os.RemoveAll(dir)

			c := config.Config{}
			c.Segment.MaxStoreBytes = 32
			log, err := log.NewLog(dir, c)
			require.NoError(t, err)

			fn(t, log)
		})
	}
}

func testAppendRead(t *testing.T, log *log.Log) {
	append := &log_v1.Record{Value: []byte("hello world")}
	offset, err := log.Append(append)
	require.NoError(t, err)
	require.Equal(t, uint64(0), offset)

	read, err := log.Read(offset)
	require.NoError(t, err)
	require.Equal(t, append.Value, read.Value)
}

func testOutOfRangeError(t *testing.T, log *log.Log) {
	read, err := log.Read(1)
	require.Nil(t, read)
	require.Error(t, err)
}

func testInitExistingSegments(t *testing.T, logInstance *log.Log) {
	append := &log_v1.Record{Value: []byte("hello world")}
	for range 3 {
		_, err := logInstance.Append(append)
		require.NoError(t, err)
	}
	require.NoError(t, logInstance.Close())

	lowOffset, err := logInstance.LowestOffset()
	require.NoError(t, err)
	require.Equal(t, uint64(0), lowOffset)

	hightOffset, err := logInstance.HighestOffset()
	require.NoError(t, err)
	require.Equal(t, uint64(2), hightOffset)

	lg, err := log.NewLog(logInstance.Dir, logInstance.Config)

	lowOffset, err = lg.LowestOffset()
	require.NoError(t, err)
	require.Equal(t, uint64(0), lowOffset)

	hightOffset, err = lg.HighestOffset()
	require.NoError(t, err)
	require.Equal(t, uint64(2), hightOffset)
}

func testReader(t *testing.T, log *log.Log) {
	append := &log_v1.Record{Value: []byte("hello world")}
	offset, err := log.Append(append)
	require.NoError(t, err)
	require.Equal(t, uint64(0), offset)

	reader := log.Reader()
	data, err := io.ReadAll(reader)
	require.NoError(t, err)

	read := &log_v1.Record{}
	err = proto.Unmarshal(data[store.LenWidth:], read)
	require.NoError(t, err)
	require.Equal(t, append.Value, read.Value)
}

func testTruncate(t *testing.T, logInstance *log.Log) {
	append := &log_v1.Record{Value: []byte("hello world")}
	for range 3 {
		_, err := logInstance.Append(append)
		require.NoError(t, err)
	}
	err := logInstance.Truncate(1)
	require.NoError(t, err)

	_, err = logInstance.Read(0)
	require.Error(t, err)
}
