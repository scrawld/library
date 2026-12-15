package util_test

import (
	"math"
	"testing"

	"github.com/scrawld/library/util"
	"github.com/stretchr/testify/assert"
)

func TestAbs(t *testing.T) {
	type userID int64

	assert.Equal(t, 5, util.Abs(-5))
	assert.Equal(t, 5, util.Abs(5))
	assert.Equal(t, 0, util.Abs(0))
	assert.Equal(t, int32(5), util.Abs(int32(-5)))
	assert.Equal(t, int64(5), util.Abs(int64(-5)))
	assert.Equal(t, userID(10), util.Abs(userID(-10)))
	assert.Equal(t, int64(math.MaxInt64), util.Abs(int64(math.MinInt64+1)))
	assert.Equal(t, int64(math.MinInt64), util.Abs(int64(math.MinInt64))) // 溢出
}
