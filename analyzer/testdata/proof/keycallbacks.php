<?php

namespace KeyCallbacks;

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
function filteredByKey(array $gens): void { $a = array_filter($gens, fn (int $k): bool => $k > 0, ARRAY_FILTER_USE_KEY); foreach ($a as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function filteredByUntyped(array $gens): void { $a = array_filter($gens, fn ($k): bool => $k > 0, ARRAY_FILTER_USE_KEY); foreach ($a as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function filteredByClosure(array $gens): void { $a = array_filter($gens, function (int $k): bool { return $k > 0; }, ARRAY_FILTER_USE_KEY); foreach ($a as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function filteredByCaptured(array $gens): void { $least = 1; $a = array_filter($gens, function (int $k) use ($least): bool { return $k > $least; }, ARRAY_FILTER_USE_KEY); foreach ($a as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function sortedOut(array $gens): void { $first = array_filter($gens, fn (int $k): bool => $k === 0, ARRAY_FILTER_USE_KEY); $rest = array_diff_key($gens, $first); foreach ($first as $g) { spend($g); } foreach ($rest as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function walkedByCallback(array $gens): void { $a = array_filter($gens, function (\Generator $g): bool { spend($g); return true; }); foreach ($a as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function walkedByUntyped(array $gens): void { $a = array_filter($gens, function ($g): bool { spend($g); return true; }); foreach ($a as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function walkedByArrow(array $gens): void { array_filter($gens, fn (\Generator $g): bool => iterator_count($g) > 0); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function walkedByNested(array $gens): void { $each = fn (\Generator $g): int => iterator_count($g); array_filter($gens, fn (\Generator $g): bool => $each($g) > 0); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function ranWithoutItems(array $gens): void { array_walk($gens, function (): void { echo 1; }); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function walkedByHeld(array $gens): void { $f = function (\Generator $g): bool { spend($g); return true; }; array_filter($gens, $f); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function walkedByEither(array $gens, bool $c): void { $f = $c ? function (\Generator $g): bool { spend($g); return true; } : function (\Generator $g): bool { return true; }; array_filter($gens, $f); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function walkedInLoop(array $gens): void { foreach ([1, 2] as $i) { array_filter($gens, function (\Generator $g): bool { spend($g); return true; }); echo $i; } }
/** @param array<int, \Generator<int, int>> $gens */
function filteredByHeld(array $gens): void { $f = fn (int $k): bool => $k > 0; $a = array_filter($gens, $f, ARRAY_FILTER_USE_KEY); foreach ($a as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function walkHeld(array $gens): void { $f = function (\Generator $g): void { spend($g); }; array_walk($gens, $f); foreach ($gens as $g) { spend($g); } }
