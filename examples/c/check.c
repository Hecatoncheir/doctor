// Минимальная команда WASI Preview 1 без libc и SDK.
typedef unsigned int u32;
struct span { const char *data; u32 size; };

#define WASI(name) __attribute__((import_module("wasi_snapshot_preview1"), import_name(#name)))
WASI(args_sizes_get) int args_sizes_get(u32 *, u32 *);
WASI(args_get) int args_get(char **, char *);
WASI(fd_write) int fd_write(u32, const struct span *, u32, u32 *);

static const char manifest[] =
    "{\"api\":1,\"id\":\"example.c\",\"name\":\"Проверка WASI на C\",\"version\":\"1.0.0\"}";
static const char result[] =
    "{\"status\":\"INFO\",\"message\":\"Модуль на C выполняется в Doctor\"}";

static int equal(const char *a, const char *b) {
    while (*a && *a == *b) { ++a; ++b; }
    return *a == *b;
}

void _start(void) {
    u32 count, bytes, written;
    char *args[2], buffer[128];
    if (args_sizes_get(&count, &bytes) || count != 2 || bytes > sizeof buffer) return;
    if (args_get(args, buffer)) return;
    struct span output;
    if (equal(args[1], "describe")) {
        output = (struct span){manifest, sizeof manifest - 1};
    } else if (equal(args[1], "check")) {
        output = (struct span){result, sizeof result - 1};
    } else {
        return;
    }
    fd_write(1, &output, 1, &written);
}
