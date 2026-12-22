<?php
namespace Checkedkeys;
class T {
 /** @var array<string, int> */ public array $c = [];
 /** @param array<mixed> $am
  * @param list<mixed> $lm
  * @template V @param array<V> $tv */
 function f(array $plain, array $am, array $lm, array $tv, $im): void {
  $c = $this->c;
  array_map(function ($a7) use ($c) { return isset($c[$a7]); }, $am);
  array_map(fn ($a7) => $a7->foo(), $am);
  array_map(fn ($a7) => $a7->foo(), $lm);
  array_map(fn ($a7) => $a7->foo(), $plain);
  array_map(fn ($a7) => $a7->foo(), $im);
  array_map(fn ($a7) => $a7->foo(), $tv);
  array_filter($im, fn ($a7) => $a7->foo());
  array_filter($im, fn ($a7) => $a7->foo(), ARRAY_FILTER_USE_KEY);
  array_walk($im, fn ($a7) => $a7->foo());
  array_find($im, fn ($a7) => $a7->foo());
  array_walk($am, fn ($a7) => $a7->foo());
  array_map(fn ($a7, $a8) => $a7->foo($a8->foo()), $am, $am);
  array_map(fn (mixed $a7) => $a7->foo(), $plain);
  array_map(fn (mixed $a7) => $a7->foo(), $am);
  array_map(fn ($a7) => $a7->foo(), ['a' => $im]);
  array_map(fn ($a7) => $a7->foo(), ['a' => $am['x']]);
 }}
