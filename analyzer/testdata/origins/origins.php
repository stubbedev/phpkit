<?php

namespace Origins;

function plain(int $given): int
{
    $x = 1;
    $x = 2;

    return $x;
}

function branches(bool $b, string $given): string
{
    if ($b) {
        $x = 'a';
    } elseif ($given === '') {
        $x = strtoupper($given);
    } else {
        return $given;
    }

    return $x;
}

function choices(?int $n, int $k): int
{
    $m = $n ?? 5;
    $o = $k ?: $m;

    return match (true) {
        $k > 1 => $o,
        $k > 0 => $x = 7,
        default => throw new \LogicException(),
    };
}

function loops(int $n): int
{
    $x = 0;
    while ($n-- > 0) {
        if ($n === 3) {
            $x = 3;
            break;
        }
        $y = $x;
        $x = 4;
        if ($n === 5) {
            return $y;
        }
    }

    return $x;
}

/** @param list<int> $all */
function each(array $all): int
{
    $last = 0;
    foreach ($all as $key => $value) {
        $last = $value;
    }
    [$first, , 'k' => $third] = [1, 2, 'k' => 3];
    if ($last > 1) {
        return $first;
    }

    return $last;
}

function changed(): int
{
    $n = 1;
    $n += 2;
    $list = [];
    $list['a'] = 3;
    if ($n > 3) {
        return count($list);
    }
    if ($n > 2) {
        return $list['a'];
    }

    return $n;
}

/** @return array<string, int> */
function built(): array
{
    $list = [];
    $list['a'] = 3;

    return $list;
}

function byReference(string $text): array
{
    preg_match('/a/', $text, $match);

    return $match;
}

function fill(int &$n): void { $n = 1; }

function refers(): int
{
    $n = 0;
    $m = &$n;
    $k = 0;
    fill($k);
    if ($k) {
        return $k;
    }

    return $n;
}

function dynamic(string $name, array $vars): int
{
    $n = 0;
    extract($vars);

    return $n;
}

function variableVariable(string $name): int
{
    $n = 0;
    $$name = 1;

    return $n;
}

function shares(): int
{
    static $count = 0;
    global $total;

    return $count;
}

function tries(): int
{
    $x = 1;
    try {
        $x = 2;
        plain(1);
        $x = 3;
    } catch (\RuntimeException $e) {
        return $x;
    } finally {
        if (plain(2) > 9) {
            return $x;
        }
    }

    return $x;
}

function closures(int $n): \Closure
{
    $k = 3;
    $by = 4;
    $inner = function () use ($k, &$by): int {
        if ($k > 1) {
            return $by;
        }

        return $k;
    };
    $short = fn(int $p): int => $p + $n;
    if ($n > 1) {
        return $inner;
    }

    return $n > 0 ? $short : fn() => $k;
}

function leaves(bool $b): int
{
    $x = 1;
    if ($b) {
        $x = 2;
        throw new \LogicException();
    }

    return $x;
}

function jumps(int $n): int
{
    $x = 1;
    again:
    if ($x > 1) {
        return $x;
    }
    $x = 2;
    goto again;
}

function forgets(): ?int
{
    $x = 1;
    unset($x);

    return $x ?? null;
}

final class Hooked
{
    public int $doubled {
        set {
            $copy = $value;
            $this->doubled = $copy;
        }
    }

    public function itself(): self
    {
        $me = $this;

        return $me;
    }
}

function calls(int $n, callable $given): int
{
    $twice = fn(int $x): int => $x * 2;
    $thrice = function (int $x): int { return $x * 3; };
    $f = $n > 1 ? $twice : $thrice;
    $list = [3, 1];
    $order = static fn(int $a, int $b): int => $a <=> $b;
    usort($list, $order);
    $g = $n > 2 ? $given : $f;
    $g($n);
    $thrice->__invoke(4);

    return $f($n);
}

function includesKnown(int $n): int
{
    $x = 1;
    $level = 2;
    include __DIR__ . '/config.php';

    return $n > 1 ? $x : $level;
}

function includesUnknown(string $file): int
{
    $x = 1;
    include $file;

    return $x;
}

function evaluates(string $code): int
{
    $x = 1;
    eval($code);

    return $x;
}

function includesAny(): int
{
    $x = 1;
    include __DIR__ . '/any.php';

    return $x;
}

function includesLater(string $file, int $n): int
{
    $x = 1;
    $y = $x;
    while ($n-- > 0) {
        $z = $y;
        include $file;
        $y = 3;
    }

    return $n > 1 ? $x : ($n > 2 ? $z : 4);
}

function readsBefore(string $file): int
{
    $x = 1;
    if ($file === '') {
        return $x;
    }
    include $file;

    return 2;
}

/** @return list<int> */
function copyOfReferred(): array
{
    $list = [1];
    $first = &$list[0];
    $copy = $list;
    $first = 2;

    return $copy;
}
