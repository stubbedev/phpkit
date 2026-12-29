<?php

namespace Features\ComputedWrites;

final class Pair
{
    public int $left = 0;
    public int $right = 0;
}

function known(Pair $pair): bool
{
    $name = 'left';
    $pair->left = 1;
    $pair->{$name} = 5;

    return $pair->left === 1;
}

function stepped(Pair $pair): bool
{
    $name = 'left';
    $pair->left = 1;
    $pair->{$name}++;

    return $pair->left === 1;
}

function either(Pair $pair, bool $which): bool
{
    $name = $which ? 'left' : 'right';
    $pair->left = 1;
    $pair->{$name} = 5;

    return $pair->left === 1;
}

function any(Pair $pair, string $name): bool
{
    $pair->left = 1;
    $pair->{$name} = 5;

    return $pair->left === 1;
}

function other(Pair $pair): bool
{
    $name = 'right';
    $pair->left = 1;
    $pair->{$name} = 5;

    return $pair->left === 1;
}

function named(Pair $pair, string $name): bool
{
    $same = $pair;
    $pair->left = 1;
    $same->{$name} = 5;

    return $pair->left === 1;
}

function apart(string $name): bool
{
    $one = new Pair();
    $two = new Pair();
    $one->left = 1;
    $two->{$name} = 5;

    return $one->left === 1;
}

function referred(Pair $pair, string $name): bool
{
    $pair->left = 1;
    $value = &$pair->{$name};
    $value = 5;

    return $pair->left === 1;
}
