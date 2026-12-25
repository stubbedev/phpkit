<?php
namespace SpreadArguments;
function two(int $a, int $b): int { return $a <=> $b; }
function optional(int $a, int $b = 1): int { return $a <=> $b; }
/** @param list<int> $l */
function listed(array $l): int { return two(...$l); }
/** @param array{0: int, 1?: int} $l */
function shorter(array $l): int { return two(...$l); }
/** @param array{a: int, b?: int} $l */
function namedShorter(array $l): int { return two(...$l); }
/** @param array{a: int, ...} $l */
function open(array $l): int { return two(...$l); }
/** @param array{int}|array{int, int} $l */
function either(array $l): int { return two(...$l); }
/** @param \Traversable<int> $l */
function traversed(\Traversable $l): int { return two(...$l); }
/** @param list<string> $l */
function builtin(array $l): int { return strlen('a', ...$l); }
/** @param list<list<int>> $l */
function largest(array $l): int { return $l === [] ? 0 : max(...$l); }
/** @param array{int, int} $l */
function exact(array $l): int { return two(...$l) + max(...$l); }
/** @param array{b: int, a: int} $l */
function named(array $l): int { return two(...$l); }
/** @param non-empty-list<int> $l */
function filled(array $l): int { return two(1, ...$l) + optional(...$l) + max(1, ...$l); }
/** @param list<int> $l */
function surplus(array $l): int { return two(1, 2, ...$l); }
/** @param list<array<int>> $l
 * @return array<int> */
function merged(array $l): array { return array_merge(...$l); }
function handedOn(int $a, int $b): int { return two(...func_get_args()); }
