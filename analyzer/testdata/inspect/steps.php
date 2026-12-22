<?php

namespace App\Steps;

final class Named
{
}

/**
 * @param class-string $class
 * @param numeric-string $numeric
 * @param literal-string $literal
 * @param 'a'|'b' $either
 * @param 'a'|5 $mixed
 */
function steps(string $class, string $numeric, string $literal, string $either, string|int $mixed, string $any, ?int $count, bool $flag, int|string $key): void
{
    $letter = 'a';
    $was = $letter++;
    $is = ++$letter;
    $carried = 'Zz';
    $next = ++$carried;
    $back = --$carried;
    $empty = '';
    $one = ++$empty;
    $none = '';
    $minus = --$none;
    $digits = '5';
    $six = ++$digits;
    $float = '1.5';
    $more = ++$float;
    $nothing = null;
    $first = ++$nothing;
    $still = null;
    $null = --$still;
    $refused = '-';
    $unknown = ++$refused;
    $name = Named::class;
    $noName = ++$name;
    echo $was, $is, $letter, $next, $back, $one, $minus, $six, $more, $first, $null, $unknown, $noName;
    echo ++$class, ++$numeric, ++$literal, ++$either, ++$mixed, ++$any, --$any, ++$count, ++$flag, ++$key;
}

/** @param list<int> $rows */
function columns(array $rows): string
{
    $column = 'A';
    foreach ($rows as $row) {
        $column++;
    }
    return $column;
}
