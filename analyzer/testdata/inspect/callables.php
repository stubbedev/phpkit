<?php

/**
 * @param Closure<T>(T $value): list<T> $wrap
 */
function wrapped(Closure $wrap): void
{
    $wrap(1);
}

/**
 * @method static list<U> wrap<U of int>(U $item)
 */
class Wrapper
{
    public static function __callStatic(string $name, array $args): mixed
    {
        return $args;
    }
}

function wrapping(): void
{
    Wrapper::wrap(1);
}

/** @param callable(int &$x): void $declared */
function referenced(callable $declared, \Iterator $iterator): void
{
    $append = fn (array &$chunk, \Iterator $from) => $chunk[] = $from->current();
    $chunk = [];
    $append($chunk, $iterator);
    $appended = $chunk;
    $number = 1;
    $declared($number);
    $written = $number;
}

class CallableValueRow
{
}

/**
 * @param callable(callable(CallableValueRow, int): void): void $each
 * @param array{run: Closure(callable(CallableValueRow): void): void} $jobs
 */
function callableValueParams(callable $each, array $jobs): void
{
    $each(function ($row, $index): void {
        $seen = [$row, $index];
    });
    $jobs['run'](function ($row): void {
        $ran = $row;
    });
}
