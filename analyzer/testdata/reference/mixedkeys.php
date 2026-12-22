<?php
namespace Mixedkeys;
class T {
 /** @var array<string, int> */ public array $c = [];
 /** @param array<mixed> $am
  * @param mixed $dm */
 function f(array $plain, mixed $m, $im, array $am, $dm): void {
  $c = $this->c;
  foreach ($plain as $n) { $n['x'] = array_filter($n['x'], static fn ($name) => isset($c[$name])); }
  array_filter($plain, fn ($a1) => isset($c[$a1]));
  array_filter($am, fn ($a2) => isset($c[$a2]));
  array_filter($m, fn ($a3) => isset($c[$a3]));
  array_filter($im, fn ($a4) => isset($c[$a4]));
  array_filter($dm, fn ($a5) => isset($c[$a5]));
  array_map(fn ($a6) => isset($c[$a6]), $plain);
  array_map(fn ($a7) => isset($c[$a7]), $am);
  array_map(fn ($a8) => isset($c[$a8]), $m);
  foreach ($plain as $x1) { isset($c[$x1]); }
  foreach ($am as $x2) { isset($c[$x2]); }
  foreach ($m as $x3) { isset($c[$x3]); }
  foreach ($dm as $x4) { isset($c[$x4]); }
  isset($c[$m['x']]); isset($c[$dm['x']]);
  isset($c[$plain['x']]);
  isset($c[$am['x']]);
  $q = $plain; $q['x'] = $m; foreach ($q as $qv) { echo $c[$qv]; }
  usort($plain, fn ($u1, $u2) => $c[$u1] <=> 1);
  usort($m, fn ($u3, $u4) => $c[$u3] <=> 1);
 }}
