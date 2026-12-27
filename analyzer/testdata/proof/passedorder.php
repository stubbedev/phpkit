<?php

namespace Proof\PassedOrder;

final class Taking
{
    public function __construct(int ...$given) {}

    public static function all(int ...$given): void {}
}

/** @param array<int> $given */
function called(array $given): void
{
    call_user_func_array(static fn (int ...$all): int => count($all), $given);
    call_user_func_array(args: $given, callback: static fn (int ...$all): int => count($all));
}

/** @param array<int> $given */
function created(array $given): void
{
    (new \ReflectionClass(Taking::class))->newInstanceArgs($given);
}

/** @param array<int> $given */
function invoked(array $given): void
{
    (new \ReflectionFunction(static fn (int ...$all): int => count($all)))->invokeArgs($given);
    (new \ReflectionMethod(Taking::class, 'all'))->invokeArgs(null, $given);
}

/**
 * @param list<int> $listed
 * @param array<string, int> $named
 */
function ordered(array $listed, array $named): void
{
    call_user_func_array(static fn (int ...$all): int => count($all), $listed);
    call_user_func_array(static fn (int ...$all): int => count($all), $named);
    call_user_func_array(static fn (int ...$all): int => count($all), [5 => 2, 'x' => 1]);
    (new \ReflectionClass(Taking::class))->newInstanceArgs($listed);
}

function handed(int ...$given): void
{
    call_user_func_array(static fn (int ...$all): int => count($all), $given);
    (new \ReflectionClass(Taking::class))->newInstanceArgs($given);
}
