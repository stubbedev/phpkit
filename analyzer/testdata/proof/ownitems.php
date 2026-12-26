<?php

namespace OwnItems;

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
function selfSliced(array $gens): void { $gens = array_slice($gens, 1); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function selfFiltered(array $gens): void { $gens = array_filter($gens); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function selfMergedTwice(array $gens): void { $gens = array_merge($gens, $gens); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function selfMerged(array $gens): void { $gens = array_merge($gens, [numbers()]); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function selfSpread(array $gens): void { $gens = [...$gens, numbers()]; foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function partSlicedOff(array $gens): void { foreach ($gens as $k => $g) { if ($k === 0) { spend($g); } } $gens = array_slice($gens, 1); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function selfAppended(array $gens): void { $gens[] = numbers(); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function selfWalkedThenSliced(array $gens): void { foreach ($gens as $g) { spend($g); } $gens = array_slice($gens, 1); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function selfWalkedThenKept(array $gens): void { foreach ($gens as $g) { spend($g); } $gens = array_values($gens); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function selfWalkedThenAdded(array $gens): void { foreach ($gens as $g) { spend($g); } $gens = [...$gens, numbers()]; foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function selfWalkedThenRest(array $gens): void { foreach ($gens as $g) { spend($g); } $gens = [...$gens, numbers()]; foreach ($gens as $k => $g) { if ($k > 3) { spend($g); } } }
/** @param array<int, \Generator<int, int>> $gens */
function selfWalkedThenSelected(array $gens): void { foreach ($gens as $g) { spend($g); } $gens = array_filter($gens, fn (\Generator $g): bool => $g->valid()); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function walkedThenSelected(array $gens): void { foreach ($gens as $g) { spend($g); } $rest = array_filter($gens, fn (\Generator $g): bool => $g->valid()); foreach ($rest as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function selectedThenWalked(array $gens): void { $some = array_filter($gens, fn (\Generator $g): bool => $g->valid()); foreach ($some as $g) { spend($g); } foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function selfWalkedThenReplaced(array $gens): void { foreach ($gens as $g) { spend($g); } $gens = [numbers()]; foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function selfWalkedThenListed(array $gens): void { foreach ($gens as $g) { spend($g); } $gens = array_values(array_filter($gens, fn (\Generator $g): bool => $g->valid())); foreach ($gens as $g) { spend($g); } }
