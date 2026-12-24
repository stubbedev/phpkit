<?php

namespace Forwardedcalls;

function shout(string $a): string
{
    echo $a;
    return $a;
}

/** @phpstan-pure */
function twice(int $a): int
{
    return 2 * $a;
}

/**
 * @template T
 * @param T $a
 * @return list<T>
 * @phpstan-pure
 */
function wrap(mixed $a): array
{
    return [$a];
}

/** @throws \InvalidArgumentException */
function checked(int $a): int
{
    if ($a < 0) {
        throw new \InvalidArgumentException('negative');
    }
    return $a;
}

final class Maths
{
    /** @phpstan-pure */
    public static function half(int $a): float
    {
        return $a / 2;
    }
}

/** @param array{int} $one */
function typed(array $one, int $any): void
{
    \PHPStan\dumpType(call_user_func_array('Forwardedcalls\twice', [1]));
    \PHPStan\dumpType(call_user_func_array('Forwardedcalls\wrap', ['a']));
    \PHPStan\dumpType(call_user_func_array('Forwardedcalls\wrap', ['a' => 1]));
    \PHPStan\dumpType(call_user_func_array([Maths::class, 'half'], [1]));
    \PHPStan\dumpType(call_user_func_array(fn(int $a): string => (string) $a, [1]));
    \PHPStan\dumpType(call_user_func_array('Forwardedcalls\twice', $one));
    \PHPStan\dumpType(call_user_func('Forwardedcalls\wrap', 1));
    \PHPStan\dumpType(call_user_func_array('Forwardedcalls\twice', [$any]));
}

function discarded(int $any): void
{
    call_user_func_array('Forwardedcalls\shout', ['a']);
    call_user_func('Forwardedcalls\shout', 'a');
    call_user_func_array('Forwardedcalls\checked', [$any]);
    call_user_func('Forwardedcalls\checked', $any);
    call_user_func_array('intdiv', [1, $any]);
    call_user_func('intdiv', 1, $any);
    call_user_func_array('Forwardedcalls\twice', [1]);
    call_user_func('Forwardedcalls\twice', 1);
    call_user_func_array([Maths::class, 'half'], [1]);
    call_user_func_array('intdiv', [1, 2]);
    call_user_func('intdiv', 1, 2);
}
