<?php
namespace Yields;

/** @return \Generator<int, string, \DateTime, float> */
function received(): \Generator
{
    $sent = yield 'a';
    yield $sent->format('c');
    return 1.0;
}

/** @return \Generator<int, string, int>|\Generator<int, string, string> */
function eitherSent(): \Generator
{
    return [yield 'a'];
}

/** @return iterable<int> */
function unspecified(): iterable
{
    $sent = yield 1;
    return $sent;
}

/**
 * @param \Generator<int, int, int, bool> $generator
 * @param array<int, int> $rows
 * @return iterable<int>
 */
function delegated(\Generator $generator, array $rows): iterable
{
    $returned = yield from $generator;
    $nothing = yield from $rows;
    return [$returned, $nothing];
}

/** @return \Generator<string, string> */
function omitted(): \Generator
{
    yield 'k' => 'a';
    yield 'a';
    yield;
}
