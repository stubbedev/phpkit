<?php

namespace Nestedlistvalues;

/** @template T */
interface Box
{
}

/** @param list<array> $a */
function bare(array $a): void
{
}

/** @param list<\Traversable> $a */
function traversable(array $a): void
{
}

/** @param list<array|int> $a */
function united(array $a): void
{
}

/** @param list<?array> $a */
function nullable(array $a): void
{
}

/** @param list<list> $a */
function lists(array $a): void
{
}

/** @param list<list<array>> $a */
function nested(array $a): void
{
}

/** @param list<array{array}> $a */
function shaped(array $a): void
{
}

/** @param list<Box<array>> $a */
function boxed(array $a): void
{
}

/**
 * @template T of array
 * @param list<T> $a
 */
function bounded(array $a): void
{
}

/** @param list<array<int>> $a */
function stated(array $a): void
{
}
