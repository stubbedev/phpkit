<?php

namespace Features\RequiredParameters;

function implicitNull(int $x = null, ?int $y = null, $z = null, int|string $w = null, mixed $m = null): void
{
}

function requiredAfter(int $a = 1, int $b, ?int $c = null, int $d): void
{
}

function requiredAfterNull(int $a = null, int $b): void
{
}

function requiredAfterNullable(?int $a = null, int $b): void
{
}

function requiredAfterUnion(int|null $a = null, int $b): void
{
}

function requiredAfterMixed(mixed $a = null, int $b): void
{
}
