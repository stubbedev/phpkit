<?php

namespace App\ArrowThrows;

final class Denied extends \RuntimeException
{
}

function created(): \Closure
{
    try {
        $f = fn (): never => throw new Denied('denied');
    } catch (Denied $e) {
        $f = fn (): int => 1;
    }
    return $f;
}

/**
 * @param list<int> $values
 * @return list<int>
 */
function mapped(array $values): array
{
    try {
        return array_map(fn (int $value): int => $value > 0 ? $value : throw new Denied('denied'), $values);
    } catch (Denied $e) {
        return [];
    }
}

function invoked(): int
{
    try {
        return (fn (): int => throw new Denied('denied'))();
    } catch (Denied $e) {
        return 0;
    }
}
