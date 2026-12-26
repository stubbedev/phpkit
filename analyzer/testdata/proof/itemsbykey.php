<?php

namespace ItemsByKey;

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

/** @param array<int, \Generator<int, int>> $gens */
function appended(array $gens): void { $all = []; foreach ($gens as $k => $g) { $all[] = $gens[$k]; } foreach ($all as $x) { spend($x); } foreach ($gens as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function appendedOtherWay(array $gens): void { $all = []; foreach ($gens as $k => $g) { $all[] = $gens[$k]; } foreach ($gens as $x) { spend($x); } foreach ($all as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function appendedByKeys(array $gens): void { $all = []; foreach (array_keys($gens) as $k) { $all[] = $gens[$k]; } foreach ($all as $x) { spend($x); } foreach ($gens as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function appendedTwice(array $gens): void { $all = []; foreach ($gens as $k => $g) { $all[] = $gens[$k]; } foreach ($gens as $k => $g) { $all[] = $gens[$k]; } foreach ($all as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function appendedOnce(array $gens): void { $all = []; foreach ($gens as $k => $g) { $all[] = $gens[$k]; } foreach ($all as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function sorted(array $gens): void { $a = []; $b = []; foreach ($gens as $k => $g) { if ($k === 0) { $a[] = $gens[$k]; } else { $b[] = $gens[$k]; } } foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function sortedThenAll(array $gens): void { $a = []; foreach ($gens as $k => $g) { if ($k === 0) { $a[] = $gens[$k]; } } foreach ($a as $x) { spend($x); } foreach ($gens as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function startedOver(array $gens): void { foreach ($gens as $k => $g) { $all = []; $all[] = $gens[$k]; foreach ($all as $x) { spend($x); } } }
/** @param array<int, \Generator<int, int>> $gens */
function replaced(array $gens): void { $all = []; foreach ($gens as $k => $g) { $all[] = $gens[$k]; $gens[$k] = numbers(); } foreach ($all as $x) { spend($x); } foreach ($gens as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function emptied(array $gens): void { $all = []; foreach ($gens as $k => $g) { $all[] = $gens[$k]; } $all = [numbers()]; foreach ($all as $x) { spend($x); } foreach ($gens as $x) { spend($x); } }
