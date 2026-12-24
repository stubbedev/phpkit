<?php
namespace Spreadarity;

function none(): int
{
    $args = [];
    return strlen(...$args);
}

function tooMany(): int
{
    $args = ['a', 'b'];
    return strlen(...$args);
}

function listed(): mixed
{
    $args = [];
    return \call_user_func_array(strlen(...), $args);
}

function listedTooMany(): mixed
{
    $args = ['a', 'b'];
    return \call_user_func_array('strlen', $args);
}

function listedName(): mixed
{
    $args = ['a', 'x' => 1];
    return \call_user_func_array('strlen', $args);
}

function exact(): int
{
    $args = ['a'];
    return strlen(...$args) + strlen(...['b']);
}

/** @param list<string> $args */
function unknown(array $args): int
{
    \call_user_func_array('strlen', $args);
    return strlen(...$args);
}

/** @param array{0: string, 1?: string} $args */
function optional(array $args): int
{
    return strlen(...$args);
}

/** @param array{}|array{string, string} $args */
function either(array $args): int
{
    return strlen(...$args);
}
