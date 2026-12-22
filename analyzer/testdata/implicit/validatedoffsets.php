<?php
namespace Validatedoffsets;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class U {
  public function __set(string $n, mixed $v) { $this->u[$n] = $v; }
  /** @var array<mixed> */ private array $u = [];
  /** @return mixed */
  public function nothing() { }
  public function a(array $payload, bool $c, string $code): void {
    foreach (['iv', 'value'] as $item) {
      if (!isset($payload[$item]) || !is_string($payload[$item])) { return; }
    }
    show($payload['iv']); show($payload);
    show($item);
  }
  /** @param list<int> $l */
  public function b(array $l, bool $c, string $code, int $e): void {
    if ($c) { $j = 1; }
    if ($j > $e) { echo $j; } else { echo $j; }
    if ($c) { $k = 1; }
    if ($k) { echo $k; } else { echo $k; }
    if ($c) { $m = 1; }
    if ($c) { $n = 1; }
    if (is_int($n)) { echo $n; } else { echo $n; }
    if ($c) { $o = 1; }
    if ($o < 10 && $e) { echo $o; } else { echo $o; }
    if ($c) { $p = 1; }
    if ($e < $p) { echo $p; }
    echo $p;
    if ($c) { $q = 1; }
    if ($q == $e) { echo $q; }
    if ($c) { $r = 1; }
    if ($r !== null) { echo $r; }
    if ($c) { $t = 1; }
    if ($t != 1) { echo $t; }
  }
  public function t(string $code): void {
    $orig = token_get_all($code);
    $n = count($orig);
    for ($i = 0; $i < $n; $i++) {
      $token = $orig[$i];
      if (is_string($token)) { continue; }
      $text = $token[1];
      show($token);
      if ($i + 1 < $n && $orig[$i + 1][0] === T_WHITESPACE) {
        $orig[$i + 1][1] = 'a' . $orig[$i + 1][1];
        $orig[$i + 1][2]--;
        show($orig);
      }
      for ($j = $i + 1; $j < $n; $j++) { if ($orig[$j][0] !== 5) { break; } }
      show($orig);
      show($j);
      if ($j > $i) { show($j); }
    }
    show($orig);
  }
}
