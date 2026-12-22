<?php
namespace Narrowedelements;
class U {
  /** @param array $x */ public function f1($x): void { if (is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array $x */ public function f2($x): void { if (is_iterable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array $x */ public function f3($x): void { if (is_countable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array $x */ public function f4($x): void { if (is_array($x) && count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array $x */ public function f5($x): void { if ($x && is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array $x */ public function f6($x): void { if (is_array($x) && $x) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array $x */ public function f7($x): void { if (count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array $x */ public function f8($x): void { if (!empty($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array $x */ public function f9($x): void { if ($x !== []) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array $x */ public function f10($x): void { if (!is_string($x) && !is_null($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|string $x */ public function f12($x): void { if (is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|string $x */ public function f13($x): void { if (is_iterable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|string $x */ public function f14($x): void { if (is_countable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|string $x */ public function f15($x): void { if (is_array($x) && count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|string $x */ public function f16($x): void { if ($x && is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|string $x */ public function f17($x): void { if (is_array($x) && $x) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|string $x */ public function f18($x): void { if (count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|string $x */ public function f19($x): void { if (!empty($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|string $x */ public function f20($x): void { if ($x !== []) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|string $x */ public function f21($x): void { if (!is_string($x) && !is_null($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|string $x */ public function f22($x): void { if (is_array($x) || $x instanceof \Traversable) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|null $x */ public function f23($x): void { if (is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|null $x */ public function f24($x): void { if (is_iterable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|null $x */ public function f25($x): void { if (is_countable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|null $x */ public function f26($x): void { if (is_array($x) && count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|null $x */ public function f27($x): void { if ($x && is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|null $x */ public function f28($x): void { if (is_array($x) && $x) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|null $x */ public function f29($x): void { if (count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|null $x */ public function f30($x): void { if (!empty($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|null $x */ public function f31($x): void { if ($x !== []) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|null $x */ public function f32($x): void { if (!is_string($x) && !is_null($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|null $x */ public function f33($x): void { if (is_array($x) || $x instanceof \Traversable) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Closure $x */ public function f34($x): void { if (is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Closure $x */ public function f35($x): void { if (is_iterable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Closure $x */ public function f36($x): void { if (is_countable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Closure $x */ public function f37($x): void { if (is_array($x) && count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Closure $x */ public function f38($x): void { if ($x && is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Closure $x */ public function f39($x): void { if (is_array($x) && $x) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Closure $x */ public function f40($x): void { if (count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Closure $x */ public function f41($x): void { if (!empty($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Closure $x */ public function f42($x): void { if ($x !== []) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Closure $x */ public function f43($x): void { if (!is_string($x) && !is_null($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Closure $x */ public function f44($x): void { if (is_array($x) || $x instanceof \Traversable) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param string|array|int|null $x */ public function f45($x): void { if (is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param string|array|int|null $x */ public function f46($x): void { if (is_iterable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param string|array|int|null $x */ public function f47($x): void { if (is_countable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param string|array|int|null $x */ public function f48($x): void { if (is_array($x) && count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param string|array|int|null $x */ public function f49($x): void { if ($x && is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param string|array|int|null $x */ public function f50($x): void { if (is_array($x) && $x) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param string|array|int|null $x */ public function f51($x): void { if (count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param string|array|int|null $x */ public function f52($x): void { if (!empty($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param string|array|int|null $x */ public function f53($x): void { if ($x !== []) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param string|array|int|null $x */ public function f54($x): void { if (!is_string($x) && !is_null($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param string|array|int|null $x */ public function f55($x): void { if (is_array($x) || $x instanceof \Traversable) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param iterable $x */ public function f56($x): void { if (is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param iterable $x */ public function f57($x): void { if (is_iterable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param iterable $x */ public function f58($x): void { if (is_countable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param iterable $x */ public function f59($x): void { if (is_array($x) && count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param iterable $x */ public function f60($x): void { if ($x && is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param iterable $x */ public function f61($x): void { if (is_array($x) && $x) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param iterable $x */ public function f62($x): void { if (count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param iterable $x */ public function f63($x): void { if (!empty($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param iterable $x */ public function f64($x): void { if ($x !== []) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param iterable $x */ public function f65($x): void { if (!is_string($x) && !is_null($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param iterable $x */ public function f66($x): void { if (is_array($x) || $x instanceof \Traversable) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Traversable $x */ public function f67($x): void { if (is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Traversable $x */ public function f68($x): void { if (is_iterable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Traversable $x */ public function f69($x): void { if (is_countable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Traversable $x */ public function f70($x): void { if (is_array($x) && count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Traversable $x */ public function f71($x): void { if ($x && is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Traversable $x */ public function f72($x): void { if (is_array($x) && $x) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Traversable $x */ public function f73($x): void { if (count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Traversable $x */ public function f74($x): void { if (!empty($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Traversable $x */ public function f75($x): void { if ($x !== []) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Traversable $x */ public function f76($x): void { if (!is_string($x) && !is_null($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|\Traversable $x */ public function f77($x): void { if (is_array($x) || $x instanceof \Traversable) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param callable $x */ public function f78($x): void { if (is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param callable $x */ public function f79($x): void { if (is_iterable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param callable $x */ public function f80($x): void { if (is_countable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param callable $x */ public function f82($x): void { if ($x && is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param callable $x */ public function f83($x): void { if (is_array($x) && $x) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param callable $x */ public function f85($x): void { if (!empty($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param callable $x */ public function f87($x): void { if (!is_string($x) && !is_null($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param callable $x */ public function f88($x): void { if (is_array($x) || $x instanceof \Traversable) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|callable $x */ public function f89($x): void { if (is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|callable $x */ public function f90($x): void { if (is_iterable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|callable $x */ public function f91($x): void { if (is_countable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|callable $x */ public function f92($x): void { if (is_array($x) && count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|callable $x */ public function f93($x): void { if ($x && is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|callable $x */ public function f94($x): void { if (is_array($x) && $x) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|callable $x */ public function f95($x): void { if (count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|callable $x */ public function f96($x): void { if (!empty($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|callable $x */ public function f97($x): void { if ($x !== []) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|callable $x */ public function f98($x): void { if (!is_string($x) && !is_null($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  /** @param array|callable $x */ public function f99($x): void { if (is_array($x) || $x instanceof \Traversable) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f100(array $x): void { if (is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f101(array $x): void { if (is_iterable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f102(array $x): void { if (is_countable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f103(array $x): void { if (is_array($x) && count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f104(array $x): void { if ($x && is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f105(array $x): void { if (is_array($x) && $x) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f106(array $x): void { if (count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f107(array $x): void { if (!empty($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f108(array $x): void { if ($x !== []) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f109(array $x): void { if (!is_string($x) && !is_null($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f111(?array $x): void { if (is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f112(?array $x): void { if (is_iterable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f113(?array $x): void { if (is_countable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f114(?array $x): void { if (is_array($x) && count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f115(?array $x): void { if ($x && is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f116(?array $x): void { if (is_array($x) && $x) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f117(?array $x): void { if (count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f118(?array $x): void { if (!empty($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f119(?array $x): void { if ($x !== []) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f120(?array $x): void { if (!is_string($x) && !is_null($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f121(?array $x): void { if (is_array($x) || $x instanceof \Traversable) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f122(array|string $x): void { if (is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f123(array|string $x): void { if (is_iterable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f124(array|string $x): void { if (is_countable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f125(array|string $x): void { if (is_array($x) && count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f126(array|string $x): void { if ($x && is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f127(array|string $x): void { if (is_array($x) && $x) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f128(array|string $x): void { if (count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f129(array|string $x): void { if (!empty($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f130(array|string $x): void { if ($x !== []) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f131(array|string $x): void { if (!is_string($x) && !is_null($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f132(array|string $x): void { if (is_array($x) || $x instanceof \Traversable) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f133(iterable $x): void { if (is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f134(iterable $x): void { if (is_iterable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f135(iterable $x): void { if (is_countable($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f136(iterable $x): void { if (is_array($x) && count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f137(iterable $x): void { if ($x && is_array($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f138(iterable $x): void { if (is_array($x) && $x) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f139(iterable $x): void { if (count($x) > 0) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f140(iterable $x): void { if (!empty($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f141(iterable $x): void { if ($x !== []) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f142(iterable $x): void { if (!is_string($x) && !is_null($x)) { foreach ($x as $v) { $z = strlen($v); } } }
  public function f143(iterable $x): void { if (is_array($x) || $x instanceof \Traversable) { foreach ($x as $v) { $z = strlen($v); } } }
}
