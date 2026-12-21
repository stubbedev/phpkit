<?php

/** @return Generator<string, int, mixed, void> */
function generatedPairs(): Generator
{
    yield 'a' => 1;
}

/** @param array<string, int> $items */
function generatorClosures(array $items): void
{
    $delegating = function () use ($items) { foreach ($items as $item) { yield from generatedPairs(); } };
    $keyed = function () { yield 1; yield 'k' => 2.0; return 'x'; };
    $received = function () { $sent = yield; };
    $fromArray = function () { yield from [1, 2]; };
    $declared = function (): Generator { yield 1; };
    $arrow = fn () => yield 'a' => 1;
}
