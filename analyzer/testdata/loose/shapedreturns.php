<?php

namespace ShapedReturns;

/** @return array<int, string|null> */
function parsed(string $callable): array
{
    return explode('@', $callable, 2) + [1 => null];
}

/** @return array{class-string, string} */
function classCallable(string $callable): array
{
    return parsed($callable);
}

/** @param array{0: string} $first */
function takesFirst(array $first): void
{
}

/** @param array<int, string> $listed */
function passesListed(array $listed): void
{
    takesFirst($listed);
}

/** @param array<string, string> $named */
function passesNamed(array $named): void
{
    takesFirst($named);
}
