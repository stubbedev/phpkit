<?php
namespace Agreed\Walkedarrays;
/** @param array{string, string} $q */
function quote(array $q): string { return implode('.', $q); }
function a(): void { $c = [['T', 'N'], ['T', 'M']]; array_walk($c, function (&$x) { $x = quote($x); }); \Agreed\shown($c); }
function b(): void { $c = [['T', 'N'], ['T', 'M']]; array_walk($c, function (array &$x) { $x = [1]; }); \Agreed\shown($c); }
function c(): void { $c = [['T', 'N'], ['T', 'M']]; array_walk($c, function ($x) { echo $x[0]; }); \Agreed\shown($c); }
function d(): void { $c = ['a' => 1]; array_walk($c, function (&$x, $k) { $x = 5; }); \Agreed\shown($c); }
function e(callable $f): void { $c = ['a' => 1]; array_walk($c, $f); \Agreed\shown($c); }
/** @param callable(int, int): void $f */
function f(callable $f): void { $c = ['a' => 1]; array_walk($c, $f); \Agreed\shown($c); }
function g(): void { $c = ["a" => 1]; array_walk($c, function (&$x) { $x = "b"; }); foreach ($c as $v) { if (is_string($v)) { echo $v; } } foreach ($c as $v) { if ($v === 1) { echo 2; } } }
