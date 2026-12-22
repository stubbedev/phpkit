<?php
namespace Issetoffsets;
interface LI { /** @param mixed $level */ function log($level): void; }
class F implements LI {
  private array $nat = [];
  /** @var array */ private $doc = [];
  /** @var array<mixed> */ private $docm = [];
  /** @var mixed[] */ private $docb = [];
  private array $map = [];
  public function log($level): void {
    if (!isset($this->map[$level])) { throw new \Exception; }
    echo $this->map[$level];
    echo $this->nat[$level];
  }
  public function log2(mixed $level, $im, array $nat): void {
    if (!isset($nat[$level])) { throw new \Exception; }
    echo $nat[$level];
    if (!isset($nat[$im])) { throw new \Exception; }
    echo $nat[$im];
    if (!isset($this->docb[$level])) { throw new \Exception; }
    echo $this->docb[$level];
  }
  /** @param array $doc
   * @param mixed[] $docb */
  public function a(array $nat, $doc, $docb, mixed $m, $im): void {
    $x = array_shift($nat); strlen($x);
    $x = array_shift($doc); strlen($x);
    $x = array_shift($docb); strlen($x);
    $x = array_shift($this->nat); strlen($x);
    $x = array_shift($this->doc); strlen($x);
    $x = array_shift($this->docm); strlen($x);
    $x = array_shift($this->docb); strlen($x);
    $x = array_pop($this->docb); strlen($x);
    strlen($nat[0]);
    strlen($doc[0]);
    strlen($docb[0]);
    $x = unserialize('x'); strlen($x);
    $x = json_decode('x', true); strlen($x);
    strlen(unserialize('x'));
    foreach ($doc as $v) { strlen($v); }
    foreach ($nat as $v) { strlen($v); }
    strlen(reset($doc));
    +$m; -$m; ~$m; -$im; +$im; ~$im;
    $m['a']['b'];
    if (is_string($m)) {} else { strlen($m); }
    if (!is_string($m)) { $m = 'x'; }
    strlen($m);
    $m2 = $doc[0]; if (is_array($m2)) { strlen($m2[0]); foreach ($m2 as $k => $v) { strlen($v); $this->docb[$k] = 1; } }
    $m3 = $im; if (is_array($m3)) { strlen($m3[0]); foreach ($m3 as $k => $v) strlen($v); }
    if (is_array($docb[1]) && isset($docb[1]['a'])) { strlen($docb[1]['a']); }
    if (isset($doc['d']['c'])) { strlen($doc['d']['c']); }
    if (isset($nat['d']['c'])) { strlen($nat['d']['c']); }
    $v = $doc['x'] ?? null; strlen($v);
    $v = $im['x'] ?? $doc; strlen($v);
    $v = $doc['x'] ?? $im; strlen($v);
    array_map(fn ($x) => strlen($x), $doc);
    array_map(fn ($x) => strlen($x), $docb);
    array_map(function ($x) { return strlen($x); }, $nat);
  }
}
