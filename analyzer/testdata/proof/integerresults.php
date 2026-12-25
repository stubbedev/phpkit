<?php
namespace IntegerResults;
/** @param list<int> $n */
function sum(array $n): int { return array_sum($n); }
function variadic(int ...$n): int { return array_sum($n); }
/** @param array{int, int} $n */
function pair(array $n): int { return array_sum($n); }
/** @param list<int> $n */
function product(array $n): int { return array_product($n); }
function absolute(int $n): int { return abs($n); }
/** @param array{int<0, 5>, int<0, 9>} $n */
function smallSum(array $n): int { return array_sum($n); }
/** @param list<int<0, 255>> $n */
function bytes(array $n): int { return array_sum($n); }
/** @param array{int<0, 5>, int<0, 9>} $n */
function smallProduct(array $n): int { return array_product($n); }
/** @param int<0, max> $n */
function natural(int $n): int { return abs($n); }
/** @param list<float> $n */
function floats(array $n): float { return array_sum($n) + abs(1.5); }
