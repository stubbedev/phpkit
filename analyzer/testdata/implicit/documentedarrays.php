<?php
namespace Documentedarrays;
class P implements \ArrayAccess {
  public function offsetExists(mixed $o): bool { return true; }
  public function offsetGet(mixed $o): mixed { return 1; }
  public function offsetSet(mixed $o, mixed $v): void { }
  public function offsetUnset(mixed $o): void { }
}
class U {
  /** @var array */ private $doc = [];
  /** @param array $doc
   * @param mixed[] $docb
   * @param callable $cb
   * @param array|\ArrayAccess $aa
   * @param \Closure $cl
   * @param array{a: mixed} $sh
   * @return mixed */
  public function a(array $nat, $doc, $docb, mixed $m, $cb, $aa, $cl, P $p, $sh, callable $ncb, \Closure $ncl, iterable $it, \Traversable $tr, \Generator $ge, \stdClass $sc, \SplFixedArray $sf, \ArrayObject $ao) {
    if (count($doc) > 0) { strlen($doc['x']); }
    if (count($this->doc) > 0) { strlen(array_shift($this->doc)); }
    if (!empty($doc)) { strlen($doc['x']); }
    if ($doc !== []) { strlen($doc['x']); }
    if ($doc) { strlen($doc['x']); }
    if (isset($doc['a'])) { strlen($doc['b']); }
    if (is_array($cb)) { strlen($cb[0]); strlen($cb[1]); }
    strlen($aa['x']);
    if (is_array($aa)) { strlen($aa['x']); }
    strlen($cb());
    strlen($cl());
    strlen($ncb());
    strlen($ncl());
    strlen($p['x']);
    strlen($sh['a']);
    strlen($this->a(...func_get_args()));
    foreach ($it as $k => $v) { strlen($v); strlen($k); }
    foreach ($tr as $k => $v) { strlen($v); strlen($k); }
    foreach ($ge as $k => $v) { strlen($v); strlen($k); }
    strlen($sc->x);
    strlen($sf[0]);
    strlen($ao[0]);
    [$a, $b] = $doc; strlen($a);
    ['x' => $a] = $m; strlen($a);
    foreach ($m as $v) { strlen($v); }
    strlen($m[0]);
    strlen($m->x);
    strlen($m->x());
    strlen($m());
    strlen((array) $m);
    strlen(((array) $m)['x']);
    strlen(((object) $m)->x);
    $c = clone $m; strlen($c);
    if (isset($m['a']) && $m['a'] !== '') { strlen($m['a']); }
    if (is_string($m) || is_array($m)) { return $m[0]; }
    strlen($m);
    $e = $m ?: 'x'; strlen($e);
    $e = $m['x'] ?? 'x'; strlen($e);
    $e = $cl ? $m : 'x'; strlen($e);
    $x = array_merge($doc, $nat); strlen($x[0]);
    $x = array_merge($doc, $docb); strlen($x[0]);
    $x = $doc + $docb; strlen($x[0]);
    $x = array_filter($doc); strlen($x[0]);
    $x = array_map(fn ($x) => $x, $doc); strlen($x[0]);
    $x = array_reverse($doc); strlen($x[0]);
    $x = array_slice($doc, 1); strlen($x[0]);
    $x = array_values($doc); strlen($x[0]);
    $x = array_unique($doc); strlen($x[0]);
    $x = array_diff($doc, [1]); strlen($x[0]);
    $x = array_combine($doc, $doc); strlen($x[0]);
    $x = array_fill_keys(['a'], $m); strlen($x['a']);
    $x = array_column($doc, 'a'); strlen($x[0]);
    $x = array_chunk($doc, 2); strlen($x[0][0]);
    $x = array_pad($doc, 2, 1); strlen($x[0]);
    $x = array_reduce($doc, fn ($c, $i) => $i, null); strlen($x);
    $x = array_splice($doc, 2); strlen($x[0]);
    $x = array_search('x', $doc); strlen($x);
    $x = end($doc); strlen($x);
    $x = iterator_to_array($tr); strlen($x[0]);
    $x = constant('ZZ'); strlen($x);
    $x = $GLOBALS['x']; strlen($x);
    $x = $_GET['x']; strlen($x);
    $x = $_SERVER['x']; strlen($x);
    $x = require 'x.php'; strlen($x);
    $x = eval('x'); strlen($x);
    $x = max($doc); strlen($x);
    $x = call_user_func($cb); strlen($x);
    $x = call_user_func_array($cb, []); strlen($x);
    $x = $m; $x['y'] = 1; strlen($x);
    $x = $doc; $x['y'] = 1; strlen($x['z']); strlen($x['y']);
    $x = $doc; $x['y'][] = 1; strlen($x['z']); strlen($x['y']);
    $x = $doc; unset($x['y']); strlen($x['z']);
    $x = $doc; uasort($x, fn ($a, $b) => 1); strlen($x['z']);
    $x = $doc; sort($x); strlen($x[0]);
    $x = $doc; foreach ($x as $k => $v) { $x[$k] = $v; } strlen($x[0]);
    $x = $doc; foreach ($x as $k => &$v) { $v = 1; } strlen($x[0]);
    $x = []; foreach ($doc as $k => $v) { $x[$k] = $v; } strlen($x[0]);
    $x = []; foreach ($doc as $k => $v) { $x[] = $v; } strlen($x[0]);
    $x = [...$doc]; strlen($x[0]);
    $x = ['a' => 1, ...$doc]; strlen($x[0]);
    $x = match(true) { $m === 1 => $m, default => 1 }; strlen($x);
    return 1;
  }
}
