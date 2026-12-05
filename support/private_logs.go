package support

import (
	"context"
	"log/slog"
	"regexp"
)

var resetLink = regexp.MustCompile(`/reset-password/[^\s?"<>]+`)

type PrivateLogs struct{ Next slog.Handler }

func (h PrivateLogs) Enabled(ctx context.Context, level slog.Level) bool {
	return h.Next.Enabled(ctx, level)
}
func (h PrivateLogs) Handle(ctx context.Context, record slog.Record) error {
	clean := slog.NewRecord(record.Time, record.Level, resetLink.ReplaceAllString(record.Message, "/reset-password/[redacted]"), record.PC)
	record.Attrs(func(attr slog.Attr) bool { clean.AddAttrs(privateAttr(attr)); return true })
	return h.Next.Handle(ctx, clean)
}
func (h PrivateLogs) WithAttrs(attrs []slog.Attr) slog.Handler {
	clean := make([]slog.Attr, len(attrs))
	for i, attr := range attrs {
		clean[i] = privateAttr(attr)
	}
	return PrivateLogs{h.Next.WithAttrs(clean)}
}
func (h PrivateLogs) WithGroup(name string) slog.Handler { return PrivateLogs{h.Next.WithGroup(name)} }
func privateAttr(attr slog.Attr) slog.Attr {
	attr.Value = attr.Value.Resolve()
	switch attr.Value.Kind() {
	case slog.KindString:
		attr.Value = slog.StringValue(resetLink.ReplaceAllString(attr.Value.String(), "/reset-password/[redacted]"))
	case slog.KindAny:
		if err, ok := attr.Value.Any().(error); ok {
			attr.Value = slog.StringValue(resetLink.ReplaceAllString(err.Error(), "/reset-password/[redacted]"))
		}
	case slog.KindGroup:
		group := attr.Value.Group()
		clean := make([]slog.Attr, len(group))
		for i, entry := range group {
			clean[i] = privateAttr(entry)
		}
		attr.Value = slog.GroupValue(clean...)
	}
	return attr
}
