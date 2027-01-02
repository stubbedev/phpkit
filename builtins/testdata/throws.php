<?php
// Calls the functions of PHP with many arguments of the types they take and lists the classes
// of what each throws. What is given an object runs code of it: a function that is seen to
// throw nothing of its own only without any is marked as plain, and one that only ever gave its
// result without a warning as quiet, or as silent if that holds for objects as well.
declare(strict_types=1);

require __DIR__ . '/asking.php';

const CALLS = 1500;
const TIMEOUTS = 5;
const EXTENSIONS = ['Core', 'ctype', 'date', 'hash', 'iconv', 'json', 'mbstring', 'pcre', 'random', 'standard'];

/** Calls a function in a child from one call on, and gives where it stopped and what was thrown. */
function tried(ReflectionFunction $f, bool $nested, int $from): array {
    [$here, $there] = stream_socket_pair(STREAM_PF_UNIX, STREAM_SOCK_STREAM, 0);
    $child = pcntl_fork();
    if ($child === 0) {
        fclose($here);
        fclose(STDOUT);
        fclose(STDERR);
        set_error_handler(fn() => (bool) fwrite($there, "?\n"));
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
    $warns = false;
    while (($line = fgets($here)) !== false) {
        if ($line[0] === 'x') {
            $at = -1;
        } elseif ($line[0] === '!') {
            $thrown[substr($line, 1, -1)] = true;
        } elseif ($line[0] === '?') {
            $warns = true;
        } else {
            $at = (int) $line;
        }
    }
    fclose($here);
    posix_kill($child, SIGKILL);
    pcntl_waitpid($child, $status);
    return [$at, $thrown, $warns, pcntl_wifsignaled($status) && pcntl_wtermsig($status) === SIGXCPU];
}

/** Gives the classes that calls of a function throw and whether PHP warned, or null where it cannot be called. */
function thrown(ReflectionFunction $f, bool $nested): ?array {
    $all = [];
    $warned = false;
    $timeouts = 0;
    for ($i = 0; $i < CALLS; $i++) {
        [$i, $thrown, $warns, $timeout] = tried($f, $nested, $i);
        $timeouts += $timeout ? 1 : 0;
        if ($i < 0 || $timeouts > TIMEOUTS) {
            return null;
        }
        $all += $thrown;
        $warned = $warned || $warns;
    }
    return [$all, $warned];
}

$lines = [];
foreach (EXTENSIONS as $extension) {
    foreach (get_extension_funcs(strtolower($extension)) ?: [] as $name) {
        $f = new ReflectionFunction($name);
        if (!isTried($f)) {
            continue;
        }
        $tried = thrown($f, false);
        if (getenv('VERBOSE')) {
            fwrite(STDERR, $name . ' ' . json_encode($tried) . "\n");
        }
        if ($tried === null || isset($tried[0][DomainException::class])) {
            continue;
        }
        [$plain, $warns] = $tried;
        ksort($plain);
        [$withObjects, $warnsOfObjects] = thrown($f, true) ?? [null, true];
        $always = $plain === [] && $withObjects === [];
        $says = match (true) {
            $warns => 'warns',
            $warnsOfObjects => 'quiet',
            default => 'silent',
        };
        $lines[$name] = $name . ($always ? ' any' : ' plain') . ' ' . $says . ($plain === [] ? '' : ' ' . implode(',', array_keys($plain)));
    }
}
ksort($lines, SORT_STRING);
echo implode("\n", $lines), "\n";
