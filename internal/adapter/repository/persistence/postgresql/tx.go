package postgresql

import (
	"context"
	"errors"

	queries "github.com/GiaBao0510/CleanArchitecture-templates/gen/sqlc/postgres"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/port"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// khóa riêng dùng để gắn giao dịch vào context. Dùng kiểu riêng giúp tránh đụng khóa với các package khác.
type txKey struct{}

// giữ *pgxpool.Pool để bắt đầu giao dịch.
type TxManager struct{ pool *pgxpool.Pool }

func NewTxManager(pool *pgxpool.Pool) *TxManager { return &TxManager{pool: pool} }

//  kiểm tra lúc biên dịch rằng *TxManager thỏa interface port.TxManager.
var _ port.TxManager = (*TxManager)(nil) 

// WithinTx: fn trả nil -> COMMIT; trả lỗi hoặc panic -> ROLLBACK.
// Repository gọi bằng ctx mà fn nhận được sẽ tự dùng chung giao dịch
func (m *TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {

	// Nếu context đã có giao dịch, hàm gọi thẳng fn(ctx). Điều này tránh mở giao dịch lồng nhau
	if _, ok := txFromContext(ctx); ok {
		return fn(ctx)
	}

	// Nếu chưa có giao dịch, hàm này gọi Begin để mở giao dịch mới.
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return mapError(err)
	}

	// Nếu xảy ra lỗi thì rollback
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			panic(p)
		}
		if err != nil { // ctx không bị hủy để rollback vẫn chạy khi request đã bị hủy
			if rb := tx.Rollback(context.WithoutCancel(ctx)); rb != nil && !errors.Is(rb, pgx.ErrTxClosed) {
				err = errors.Join(err, rb)
			}
		}
	}()

	// thêm Key: value vào context
	if err = fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}

	// Thực hiện commit
	if err = tx.Commit(ctx); err != nil {
		return mapError(err)
	}
	return nil
}

// hàm này lấy pgx.Tx từ context để cho biết context này có transition không
func txFromContext(ctx context.Context) (pgx.Tx, bool) {
	tx, ok := ctx.Value(txKey{}).(pgx.Tx)
	return tx, ok
}

// queriesFor: có giao dịch trong ctx thì dùng nó, không thì dùng pool như cũ.
func queriesFor(ctx context.Context, base *queries.Queries) *queries.Queries {
	if tx, ok := txFromContext(ctx); ok {
		return base.WithTx(tx)
	}

	return base
}
