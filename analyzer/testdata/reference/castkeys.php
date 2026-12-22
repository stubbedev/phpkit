<?php
final class Keys {
 /** @param array<int, string> $r
  * @param 'a'|null $n
  * @param array-key $u */
 public function f(array $r, ?string $k, bool $b, float $f, ?int $i, ?string $n, int|string $u, null|int|bool $m): array {
  $read = [];
  $read[$k] = 1; $read[$b] = 1; $read[$f] = 1;
  echo $r[$i]; echo $r[$b] ?? ''; echo $r[$n]; echo $r[$u];
  if (isset($r[$k])) { unset($r[$k]); }
  $lit = [$k => 1, $b => 2, $f => 3, null => 4, true => 5, 1.5 => 6, $m => 7];
  echo $r[null], $r[true], $r[1.0];
  [$k => $x] = $r;
  foreach ($r as $read[$k] => $v) { echo $v, $x; }
  $s = 'abc'; echo $s[$b]; echo $s[$k];
  $s[$b] = 'x';
  $o = new \ArrayObject(); $o[$k] = 1;
  return [$read, $lit, $o];
 }
}
