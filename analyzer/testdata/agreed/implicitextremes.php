<?php
namespace Agreed\Implicitextremes;
class C { /** @var int[] */ private array $w = []; private array $m = []; private static ?array $styles = null; private $style;
 private function a(array $row, int $column): int { $c = 0; if (isset($row[$column])) { $c = strlen('x'); }
  $cw = $this->w[$column] ?? 0;  $c = max($c, $cw); 
  return isset($this->m[$column]) && self::$styles['markdown'] !== $this->style ? min($this->m[$column], $c) : $c; }
 function b(array $row, int $column): int { $c = strlen('x'); if (isset($this->m[$column])) {  return min($this->m[$column], $c); } return 1; }
 function c(mixed $m, int $c): int { \Agreed\shown([min($m, $c), max($m, $c), min($c, $m), max($c, 1, $m)]); return min($m, $c); }
 function d(mixed $m, int $c): int { if ($m === null) return 1;  return min($m, $c); }
 /** @param list<int> $w */ function e(string $mask, int $width, array $w): string { $result = ''; $start = $last = $line = 0;
  for ($i = 0, $length = strlen($mask); $i < $length; ++$i) {
   if ('#' === $mask[$i]) { $start = $last = $i + 1; $line = 0; continue; }
   if (' ' === $mask[$i]) { if ($line >= $width) { $start = $i + 1; $line = 0; } else { ++$line; } $last = $i; continue; }
   if ($line + $w[$i] > $width && $start < $last) { \Agreed\shown([$start, $last, $line]); $start = $last = $last + 1; $line = array_sum(\array_slice($w, $start, $i - $start)); }
   if ($line && $line + $w[$i] > $width) { $start = $last = $i; $line = 0; }
   $line += $w[$i]; }
  return $result.substr($mask, $start); }
}
class G implements \IteratorAggregate { public function getIterator(): \Traversable { return new \ArrayIterator([]); } }
/** @implements \IteratorAggregate<int, int> */ class H implements \IteratorAggregate { public function getIterator(): \Traversable { return new \ArrayIterator([]); } }
class J implements \JsonSerializable { public function jsonSerialize(): array { return []; } }
class K extends \IteratorIterator { public function getInnerIterator(): ?\Iterator { return null; } }
class L extends \ArrayObject { public function getArrayCopy(): array { return []; } public function getIterator(): \Iterator { return new \ArrayIterator([]); } }
