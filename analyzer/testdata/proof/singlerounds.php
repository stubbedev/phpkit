<?php

declare(strict_types=1);

namespace SingleRounds;

/** @return \Generator<int, int> */
function numbers(): \Generator
{
    yield 1;
}

/** @param iterable<int> $items */
function spend(iterable $items): void
{
    foreach ($items as $item) {
        echo $item;
    }
}

/** @param \Generator<int, int> $g */
function oneItem(\Generator $g): void
{
    foreach ([1] as $i) {
        spend($g);
        echo $i;
    }
}

/** @param \Generator<int, int> $g */
function oneItemOrNone(\Generator $g, bool $c): void
{
    foreach ($c ? [1] : [] as $i) {
        spend($g);
        echo $i;
    }
}

/** @param \Generator<int, int> $g */
function oneItemTakenApart(\Generator $g): void
{
    foreach ([[1, 2]] as [$a, $b]) {
        spend($g);
        echo $a, $b;
    }
}

/** @param \Generator<int, int> $g */
function oneItemByReference(\Generator $g): void
{
    $one = [1];
    foreach ($one as &$i) {
        spend($g);
        $i = 2;
    }
}

/** @param array<int, \Generator<int, int>> $gens */
function oneItemOfEach(array $gens): void
{
    foreach ($gens as $g) {
        foreach ([1] as $i) {
            spend($g);
            echo $i;
        }
    }
}

/** @param \Generator<int, int> $g */
function replacedArray(\Generator $g): void
{
    $one = [1];
    foreach ($one as $i) {
        spend($g);
        $one = [2, 3];
        echo $i;
    }
}

/** @param \Generator<int, int> $g */
function countedOnce(\Generator $g): void
{
    for ($i = 0; $i < 1; $i++) {
        spend($g);
    }
}

/** @param \Generator<int, int> $g */
function countedOnceWithin(\Generator $g): void
{
    for ($i = 0; $i < 1; $i++) {
        for ($j = 0; $j < 1; $j++) {
            spend($g);
        }
    }
}

/** @param array<int, \Generator<int, int>> $gens */
function countedOnceForEach(array $gens): void
{
    foreach ($gens as $g) {
        for ($i = 0; $i < 1; $i++) {
            spend($g);
        }
    }
}

/** @param \Generator<int, int> $g */
function continued(\Generator $g, bool $c): void
{
    for ($i = 0; $i < 1; $i++) {
        if ($c) {
            continue;
        }
        spend($g);
    }
}

/** @param \Generator<int, int> $g */
function flagged(\Generator $g): void
{
    $again = true;
    while ($again) {
        $again = false;
        spend($g);
    }
}

/** @param \Generator<int, int> $g */
function countedDown(\Generator $g): void
{
    $n = 1;
    while ($n--) {
        spend($g);
    }
}

/** @param \Generator<int, int> $g */
function testedAfter(\Generator $g): void
{
    do {
        spend($g);
    } while (false);
}

/** @param \Generator<int, int> $g */
function addedOnce(\Generator $g): void
{
    $all = [];
    for ($i = 0; $i < 1; $i++) {
        $all[] = $g;
    }
    foreach ($all as $each) {
        spend($each);
    }
}

/** @param \Generator<int, int> $g */
function replacedAfter(\Generator $g): void
{
    for ($i = 0; $i < 1; $i++) {
        spend($g);
        $g = numbers();
    }
    spend($g);
}

function closedOnce(): void
{
    $h = fopen('php://memory', 'r');
    if ($h === false) {
        return;
    }
    foreach ([1] as $i) {
        fclose($h);
        echo $i;
    }
}

/** @param \Generator<int, int> $g */
function twoItems(\Generator $g): void
{
    foreach ([1, 2] as $i) {
        spend($g);
        echo $i;
    }
}

/** @param \Generator<int, int> $g */
function twiceInOneRound(\Generator $g): void
{
    foreach ([1] as $i) {
        spend($g);
        spend($g);
        echo $i;
    }
}

/** @param \Generator<int, int> $g */
function afterOneItem(\Generator $g): void
{
    foreach ([1] as $i) {
        spend($g);
        echo $i;
    }
    spend($g);
}

/** @param \Generator<int, int> $g */
function addedItem(\Generator $g): void
{
    $one = [1];
    $n = 0;
    foreach ($one as &$i) {
        spend($g);
        if ($n < 2) {
            $one[] = 2;
        }
        $n++;
    }
}

/** @param \Generator<int, int> $g */
function exchangedItem(\Generator $g): void
{
    $one = [1];
    $n = 0;
    foreach ($one as &$i) {
        spend($g);
        if ($n < 2) {
            $one[] = 2;
            unset($one[$n]);
        }
        $n++;
    }
}

/** @param \Generator<int, int> $g */
function countedTwice(\Generator $g): void
{
    for ($i = 0; $i < 2; $i++) {
        spend($g);
    }
}

/** @param \Generator<int, int> $g */
function countedUnknown(\Generator $g, int $n): void
{
    for ($i = $n; $i < 1; $i++) {
        spend($g);
    }
}

/** @param \Generator<int, int> $g */
function afterCountedOnce(\Generator $g): void
{
    for ($i = 0; $i < 1; $i++) {
        spend($g);
    }
    spend($g);
}

/** @param \Generator<int, int> $g */
function countedOnceInTwo(\Generator $g): void
{
    foreach ([1, 2] as $j) {
        for ($i = 0; $i < 1; $i++) {
            spend($g);
        }
        echo $j;
    }
}

/** @param \Generator<int, int> $g */
function flaggedAgain(\Generator $g, bool $c): void
{
    $again = 2;
    while ($again) {
        spend($g);
        $again = $c ? $again - 1 : 0;
    }
}

/** @param \Generator<int, int> $g */
function countedDownFromTwo(\Generator $g): void
{
    $n = 2;
    while ($n--) {
        spend($g);
    }
}

/** @param \Generator<int, int> $g */
function afterTestedAfter(\Generator $g): void
{
    do {
        spend($g);
    } while (false);
    spend($g);
}

/** @param \Generator<int, int> $g */
function testedAfterTwice(\Generator $g): void
{
    $i = 0;
    do {
        spend($g);
        $i++;
    } while ($i < 2);
}

/** @param \Generator<int, int> $g */
function addedTwice(\Generator $g): void
{
    $all = [];
    for ($i = 0; $i < 2; $i++) {
        $all[] = $g;
    }
    foreach ($all as $each) {
        spend($each);
    }
}

/** @param \Generator<int, int> $g */
function namedInTheRound(\Generator $g): void
{
    for ($i = 0; $i < 1; $i++) {
        $h = $g;
    }
    spend($g);
    spend($h);
}

function closedTwice(): void
{
    $h = fopen('php://memory', 'r');
    if ($h === false) {
        return;
    }
    foreach ([1, 2] as $i) {
        fclose($h);
        echo $i;
    }
}
