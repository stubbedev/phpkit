<?php
// Calls the functions of PHP with many arguments of the types they take and lists the classes
// of what each throws. What is given an object runs code of it: a function that is seen to
// throw nothing of its own only without any is marked as plain.
declare(strict_types=1);

const CALLS = 1500;
const SECONDS = 5;
const TIMEOUTS = 5;
const EXTENSIONS = ['Core', 'ctype', 'date', 'hash', 'iconv', 'json', 'mbstring', 'pcre', 'random', 'standard'];
const LEFT_OUT = '/^(ob_|output_|flush$|exit|die$|set_|restore_|spl_|autoload|register_|unregister_|error_|trigger_|user_error|debug_|assert|gc_|zend_|mail$|link$|symlink$|dl$|proc_|exec$|shell_|system$|passthru$|popen$|pcntl|posix|sleep$|usleep$|time_|getopt$|header|headers_|http_response|setcookie|setrawcookie|net_|gethost|dns_|checkdnsrr|getmxrr|fsockopen|pfsockopen|syslog$|openlog$|closelog$|ini_|cli_|sapi_|connection_|ignore_user|highlight_|show_source|php_strip|phpinfo$|phpcredits$|stream_|date_default_timezone_set$|setlocale$|mb_(internal_encoding|http_|substitute_character|language|regex_|detect_order|send_mail|ereg|split)|unserialize$|extract$|opcache|realpath_cache|umask$|config_|get_cfg_var|func_|get_defined_vars|clone$|sys_getloadavg$|getrusage$|fpassthru$|readfile$|var_dump$|debug_zval|print_r$|vfprintf$|fclose$|pclose$|fprintf$|fwrite$|fputs$|fputcsv$|ftruncate$|touch$|chmod$|chown$|chgrp$|lchown$|lchgrp$|unlink$|rename$|copy$|rmdir$|mkdir$|tempnam$|tmpfile$|file_put_contents$|chdir$|chroot$|forward_static|call_user)/';

enum Suit: string { case Hearts = 'h'; }

final class Evil implements ArrayAccess, IteratorAggregate, Countable, JsonSerializable, Stringable {
    public function __get(string $n): mixed { throw new DomainException(); }
    public function __isset(string $n): bool { throw new DomainException(); }
    public function __set(string $n, mixed $v): void { throw new DomainException(); }
    public function __call(string $n, array $a): mixed { throw new DomainException(); }
    public function __invoke(): mixed { throw new DomainException(); }
    public function __toString(): string { throw new DomainException(); }
    public function __serialize(): array { throw new DomainException(); }
    public function __debugInfo(): array { throw new DomainException(); }
    public function offsetExists(mixed $o): bool { throw new DomainException(); }
    public function offsetGet(mixed $o): mixed { throw new DomainException(); }
    public function offsetSet(mixed $o, mixed $v): void { throw new DomainException(); }
    public function offsetUnset(mixed $o): void { throw new DomainException(); }
    public function getIterator(): Iterator { throw new DomainException(); }
    public function count(): int { throw new DomainException(); }
    public function jsonSerialize(): mixed { throw new DomainException(); }
}

final class EvilStream {
    public $context;
    public function __call(string $n, array $a): mixed { throw new DomainException(); }
    public function stream_open(string $p, string $m, int $o, ?string &$q): bool { throw new DomainException(); }
    public function url_stat(string $p, int $f): array|false { throw new DomainException(); }
    public function dir_opendir(string $p, int $o): bool { throw new DomainException(); }
}

/** Gives the plain values of a type, and then those that hold an object. */
function samples(string $type, bool $nested): array {
    static $made = [];
    if (isset($made[$type . ($nested ? '+' : '')])) {
        return $made[$type . ($nested ? '+' : '')];
    }
    $strings = ['', 'a', '0', '-1', 'abc, def', '%s %d', '%n', 'NoSuchClass', 'NoSuch::X', 'evil://x', "\0", "a\0b", "\xff\xfe", '/a/', '/(', 'UTF-8', 'NoSuchEncoding', '2024-02-30', '{"a":1}', '{', 'sha256', 'a:1:{', '<b>&amp;', '>=', '1e1000', 'H*', 'Hearts', 'Suit', str_repeat('ab', 200)];
    $ints = [0, 1, -1, 2, 3, 7, 64, 255, -255, 1000, 4096, PHP_INT_MAX, PHP_INT_MIN];
    $floats = [0.0, -0.0, 1.5, -1.5, 1e15, 1e308, -1e308, NAN, INF, -INF, 1e-320];
    $arrays = [[], [1, 2, 3], ['a' => 'b', 'c' => null], ['x', 'y'], [[1], [2]], [['a' => 1], 'b'], [1.5, true, null], [NAN, PHP_INT_MAX, 'z'], [3 => 'q', -7 => ''], ['UTF-8', 'NoSuchEncoding']];
    $objects = [new Evil(), new stdClass(), fn() => throw new DomainException(), Suit::Hearts, new DateTimeImmutable('@0'), new ArrayIterator([new Evil()])];
    $inArrays = [[new Evil()], ['x' => new Evil(), 'y' => 1], [[new Evil()], [1]], [new Evil(), new Evil()], [new stdClass(), 1], [Suit::Hearts, 'a', 1.5], [STDIN]];
    $values = match ($type) {
        'string' => $strings,
        'int' => $ints,
        'float' => [...$floats, 0, 5, -3],
        'bool' => [true, false],
        'true' => [true],
        'false' => [false],
        'null' => [null],
        'callable' => $nested ? [] : [fn(mixed ...$given) => $given[0] ?? null, fn(mixed ...$given) => 1, fn(mixed ...$given) => 'x', fn(mixed ...$given) => null, fn(mixed ...$given) => []],
        'array' => $nested ? $inArrays : $arrays,
        'iterable' => $nested ? [...$inArrays, new ArrayIterator([1]), new Evil()] : $arrays,
        'mixed' => $nested ? [...$objects, ...$inArrays, STDIN] : [...$strings, ...$ints, ...$floats, ...$arrays, true, false, null],
        'object' => $nested ? $objects : [],
        default => $nested ? array_values(array_filter($objects, fn($o) => $o instanceof $type)) : [],
    };
    return $made[$type . ($nested ? '+' : '')] = $values;
}

/** Gives the types of a parameter that there are values for. */
function typesOf(ReflectionParameter $p): array {
    $type = $p->getType();
    if ($type === null) {
        return $p->isPassedByReference() ? ['null'] : ['mixed'];
    }
    $types = $type instanceof ReflectionUnionType ? $type->getTypes() : [$type];
    $names = array_map(fn($t) => $t->getName(), $types);
    if ($type->allowsNull() && !in_array('mixed', $names, true) && !in_array('null', $names, true)) {
        $names[] = 'null';
    }
    return array_values(array_filter($names, fn($n) => $n !== 'Closure'));
}

/** Gives the whole seconds of processor time that this process used. */
function secondsUsed(): int {
    $used = getrusage();
    return intdiv(($used['ru_utime.tv_sec'] + $used['ru_stime.tv_sec']) * 1_000_000 + $used['ru_utime.tv_usec'] + $used['ru_stime.tv_usec'], 1_000_000);
}

/** Calls a function in a child from one call on, and gives where it stopped and what was thrown. */
function tried(ReflectionFunction $f, bool $nested, int $from): array {
    [$here, $there] = stream_socket_pair(STREAM_PF_UNIX, STREAM_SOCK_STREAM, 0);
    $child = pcntl_fork();
    if ($child === 0) {
        fclose($here);
        fclose(STDOUT);
        fclose(STDERR);
        mt_srand(1);
        $choices = [];
        foreach ($f->getParameters() as $p) {
            $plain = array_merge(...array_map(fn($t) => samples($t, false), typesOf($p)));
            $held = $nested ? array_merge(...array_map(fn($t) => samples($t, true), typesOf($p))) : [];
            if ($plain === [] && $held === []) {
                if ($p->isOptional()) {
                    break;
                }
                fwrite($there, "x\n");
                posix_kill(posix_getpid(), SIGKILL);
            }
            $choices[] = [[...$plain, ...$held, ...$held], $p->isPassedByReference()];
            if ($p->isVariadic()) {
                $choices[] = end($choices);
            }
        }
        $required = $f->getNumberOfRequiredParameters();
        for ($i = 0; $i < CALLS; $i++) {
            $args = [];
            $n = mt_rand($required, max($required, count($choices)));
            foreach (array_slice($choices, 0, $n) as [$of, $byReference]) {
                $value = $of[mt_rand(0, count($of) - 1)];
                if ($byReference) {
                    $args[] = &$value;
                } else {
                    $args[] = $value;
                }
                unset($value);
            }
            if ($i < $from) {
                continue;
            }
            fwrite($there, "$i\n");
            posix_setrlimit(POSIX_RLIMIT_CPU, secondsUsed() + 1 + SECONDS, POSIX_RLIMIT_INFINITY);
            try {
                $f->invokeArgs($args);
            } catch (Throwable $e) {
                fwrite($there, '!' . $e::class . "\n");
            }
        }
        fwrite($there, CALLS . "\n");
        posix_kill(posix_getpid(), SIGKILL);
    }
    fclose($there);
    $at = $from;
    $thrown = [];
    while (($line = fgets($here)) !== false) {
        if ($line[0] === 'x') {
            $at = -1;
        } elseif ($line[0] === '!') {
            $thrown[substr($line, 1, -1)] = true;
        } else {
            $at = (int) $line;
        }
    }
    fclose($here);
    posix_kill($child, SIGKILL);
    pcntl_waitpid($child, $status);
    return [$at, $thrown, pcntl_wifsignaled($status) && pcntl_wtermsig($status) === SIGXCPU];
}

/** Gives the classes that calls of a function throw, or null where it cannot be called. */
function thrown(ReflectionFunction $f, bool $nested): ?array {
    $all = [];
    $timeouts = 0;
    for ($i = 0; $i < CALLS; $i++) {
        [$i, $thrown, $timeout] = tried($f, $nested, $i);
        $timeouts += $timeout ? 1 : 0;
        if ($i < 0 || $timeouts > TIMEOUTS) {
            return null;
        }
        $all += $thrown;
    }
    return $all;
}

function isTried(ReflectionFunction $f): bool {
    return !$f->isDisabled() && !preg_match(LEFT_OUT, $f->getName());
}

error_reporting(0);
ini_set('memory_limit', '64M');
spl_autoload_register(fn(string $c) => throw new DomainException());
stream_wrapper_register('evil', EvilStream::class);
$lines = [];
foreach (EXTENSIONS as $extension) {
    foreach (get_extension_funcs(strtolower($extension)) ?: [] as $name) {
        $f = new ReflectionFunction($name);
        if (!isTried($f)) {
            continue;
        }
        $plain = thrown($f, false);
        if (getenv('VERBOSE')) {
            fwrite(STDERR, $name . ' ' . json_encode($plain) . "\n");
        }
        if ($plain === null || isset($plain[DomainException::class])) {
            continue;
        }
        ksort($plain);
        $always = $plain === [] && thrown($f, true) === [];
        $lines[$name] = $name . ($always ? ' any' : ' plain') . ($plain === [] ? '' : ' ' . implode(',', array_keys($plain)));
    }
}
ksort($lines, SORT_STRING);
echo implode("\n", $lines), "\n";
