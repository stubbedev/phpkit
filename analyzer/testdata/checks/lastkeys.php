<?php

namespace LastKeys;

function afterTheLast(): array
{
    $list = [9223372036854775807 => 'a'];
    $list[] = 'b';

    return $list;
}

function inOne(): array
{
    $lists = ['a' => [9223372036854775807 => 'a']];
    $lists['a'][] = 'b';

    return $lists;
}

function beforeTheLast(): array
{
    $list = [9223372036854775806 => 'a'];
    $list[] = 'b';

    return $list;
}

function perhaps(bool $full): array
{
    $list = [];
    if ($full) {
        $list[9223372036854775807] = 'a';
    }
    $list[] = 'b';

    return $list;
}

function replaced(): array
{
    $list = [9223372036854775807 => 'a'];
    $list[9223372036854775807] = 'b';
    $list[-1] = 'c';

    return $list;
}

/** @param list<string> $list */
function unknown(array $list): array
{
    $list[] = 'b';

    return $list;
}

function caught(): array
{
    $list = [9223372036854775807 => 'a'];
    try {
        $list[] = 'b';
    } catch (\Error) {
        return [];
    }

    return $list;
}

function idleWithTheConstant(): void
{
    $list = [PHP_INT_MAX => 'a'];
    $list[] = 'b';
}
