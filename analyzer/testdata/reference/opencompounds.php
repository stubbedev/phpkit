<?php
namespace OpenCompounds;
/** @template T
 * @param T|array<string> $x */
function f1($x, int $k): mixed { $x[0] += 1; return $x; }
/** @template T
 * @param T|array<string> $x */
function f2($x, int $k): mixed { $x[0] ??= 1; return $x; }
/** @template T
 * @param T|array<string> $x */
function f3($x, int $k): mixed { $x["b"] .= 1; return $x; }
/** @template T
 * @param T|array<string> $x */
function f4($x, int $k): mixed { $x[0] = 1; return $x; }
/** @template T
 * @param T|array<string> $x */
function f5($x, int $k): mixed { $x[$k] -= 1; return $x; }
/** @template T
 * @param T|string $x */
function f6($x, int $k): mixed { $x[0] += 1; return $x; }
/** @template T
 * @param T|string $x */
function f7($x, int $k): mixed { $x[0] ??= 1; return $x; }
/** @template T
 * @param T|string $x */
function f8($x, int $k): mixed { $x["b"] .= 1; return $x; }
/** @template T
 * @param T|string $x */
function f9($x, int $k): mixed { $x[0] = 1; return $x; }
/** @template T
 * @param T|string $x */
function f10($x, int $k): mixed { $x[$k] -= 1; return $x; }
/** @template T
 * @param T|null $x */
function f11($x, int $k): mixed { $x[0] += 1; return $x; }
/** @template T
 * @param T|null $x */
function f12($x, int $k): mixed { $x[0] ??= 1; return $x; }
/** @template T
 * @param T|null $x */
function f13($x, int $k): mixed { $x["b"] .= 1; return $x; }
/** @template T
 * @param T|null $x */
function f14($x, int $k): mixed { $x[0] = 1; return $x; }
/** @template T
 * @param T|null $x */
function f15($x, int $k): mixed { $x[$k] -= 1; return $x; }
/** @template T
 * @param T|int $x */
function f16($x, int $k): mixed { $x[0] += 1; return $x; }
/** @template T
 * @param T|int $x */
function f17($x, int $k): mixed { $x[0] ??= 1; return $x; }
/** @template T
 * @param T|int $x */
function f18($x, int $k): mixed { $x["b"] .= 1; return $x; }
/** @template T
 * @param T|int $x */
function f19($x, int $k): mixed { $x[0] = 1; return $x; }
/** @template T
 * @param T|int $x */
function f20($x, int $k): mixed { $x[$k] -= 1; return $x; }
/** @template T
 * @param T|\stdClass $x */
function f21($x, int $k): mixed { $x[0] += 1; return $x; }
/** @template T
 * @param T|\stdClass $x */
function f22($x, int $k): mixed { $x[0] ??= 1; return $x; }
/** @template T
 * @param T|\stdClass $x */
function f23($x, int $k): mixed { $x["b"] .= 1; return $x; }
/** @template T
 * @param T|\stdClass $x */
function f24($x, int $k): mixed { $x[0] = 1; return $x; }
/** @template T
 * @param T|\stdClass $x */
function f25($x, int $k): mixed { $x[$k] -= 1; return $x; }
/** @template T
 * @param T|\ArrayAccess<int,int> $x */
function f26($x, int $k): mixed { $x[0] += 1; return $x; }
/** @template T
 * @param T|\ArrayAccess<int,int> $x */
function f27($x, int $k): mixed { $x[0] ??= 1; return $x; }
/** @template T
 * @param T|\ArrayAccess<int,int> $x */
function f28($x, int $k): mixed { $x["b"] .= 1; return $x; }
/** @template T
 * @param T|\ArrayAccess<int,int> $x */
function f29($x, int $k): mixed { $x[0] = 1; return $x; }
/** @template T
 * @param T|\ArrayAccess<int,int> $x */
function f30($x, int $k): mixed { $x[$k] -= 1; return $x; }
/** @template T
 * @param T|array<string>|int $x */
function f31($x, int $k): mixed { $x[0] += 1; return $x; }
/** @template T
 * @param T|array<string>|int $x */
function f32($x, int $k): mixed { $x[0] ??= 1; return $x; }
/** @template T
 * @param T|array<string>|int $x */
function f33($x, int $k): mixed { $x["b"] .= 1; return $x; }
/** @template T
 * @param T|array<string>|int $x */
function f34($x, int $k): mixed { $x[0] = 1; return $x; }
/** @template T
 * @param T|array<string>|int $x */
function f35($x, int $k): mixed { $x[$k] -= 1; return $x; }
/** @template T
 * @param T|callable $x */
function f36($x, int $k): mixed { $x[0] += 1; return $x; }
/** @template T
 * @param T|callable $x */
function f37($x, int $k): mixed { $x[0] ??= 1; return $x; }
/** @template T
 * @param T|callable $x */
function f38($x, int $k): mixed { $x["b"] .= 1; return $x; }
/** @template T
 * @param T|callable $x */
function f39($x, int $k): mixed { $x[0] = 1; return $x; }
/** @template T
 * @param T|callable $x */
function f40($x, int $k): mixed { $x[$k] -= 1; return $x; }
/** @template T
 * @param T|array{a: int} $x */
function f41($x, int $k): mixed { $x[0] += 1; return $x; } // array{a: int}
/** @template T
 * @param T|array{a: int} $x */
function f42($x, int $k): mixed { $x[0] ??= 1; return $x; } // array{a: int}
/** @template T
 * @param T|array{a: int} $x */
function f43($x, int $k): mixed { $x["b"] .= 1; return $x; } // array{a: int}
/** @template T
 * @param T|array{a: int} $x */
function f44($x, int $k): mixed { $x[0] = 1; return $x; } // array{a: int}
/** @template T
 * @param T|array{a: int} $x */
function f45($x, int $k): mixed { $x[$k] -= 1; return $x; } // array{a: int}
/** @template T
 * @param T|list<int> $x */
function f46($x, int $k): mixed { $x[0] += 1; return $x; }
/** @template T
 * @param T|list<int> $x */
function f47($x, int $k): mixed { $x[0] ??= 1; return $x; }
/** @template T
 * @param T|list<int> $x */
function f48($x, int $k): mixed { $x["b"] .= 1; return $x; }
/** @template T
 * @param T|list<int> $x */
function f49($x, int $k): mixed { $x[0] = 1; return $x; }
/** @template T
 * @param T|list<int> $x */
function f50($x, int $k): mixed { $x[$k] -= 1; return $x; }
/** @template T
 * @param T|P $x */
function f51($x, int $k): mixed { $x[0] += 1; return $x; }
/** @template T
 * @param T|P $x */
function f52($x, int $k): mixed { $x[0] ??= 1; return $x; }
/** @template T
 * @param T|P $x */
function f53($x, int $k): mixed { $x["b"] .= 1; return $x; }
/** @template T
 * @param T|P $x */
function f54($x, int $k): mixed { $x[0] = 1; return $x; }
/** @template T
 * @param T|P $x */
function f55($x, int $k): mixed { $x[$k] -= 1; return $x; }
/** @template T
 * @param T|array<string>|P $x */
function f56($x, int $k): mixed { $x[0] += 1; return $x; }
/** @template T
 * @param T|array<string>|P $x */
function f57($x, int $k): mixed { $x[0] ??= 1; return $x; }
/** @template T
 * @param T|array<string>|P $x */
function f58($x, int $k): mixed { $x["b"] .= 1; return $x; }
/** @template T
 * @param T|array<string>|P $x */
function f59($x, int $k): mixed { $x[0] = 1; return $x; }
/** @template T
 * @param T|array<string>|P $x */
function f60($x, int $k): mixed { $x[$k] -= 1; return $x; }
/** @template T
 * @param T|object $x */
function f61($x, int $k): mixed { $x[0] += 1; return $x; }
/** @template T
 * @param T|object $x */
function f62($x, int $k): mixed { $x[0] ??= 1; return $x; }
/** @template T
 * @param T|object $x */
function f63($x, int $k): mixed { $x["b"] .= 1; return $x; }
/** @template T
 * @param T|object $x */
function f64($x, int $k): mixed { $x[0] = 1; return $x; }
/** @template T
 * @param T|object $x */
function f65($x, int $k): mixed { $x[$k] -= 1; return $x; }
/** @template T
 * @param T|iterable<int> $x */
function f66($x, int $k): mixed { $x[0] += 1; return $x; }
/** @template T
 * @param T|iterable<int> $x */
function f67($x, int $k): mixed { $x[0] ??= 1; return $x; }
/** @template T
 * @param T|iterable<int> $x */
function f68($x, int $k): mixed { $x["b"] .= 1; return $x; }
/** @template T
 * @param T|iterable<int> $x */
function f69($x, int $k): mixed { $x[0] = 1; return $x; }
/** @template T
 * @param T|iterable<int> $x */
function f70($x, int $k): mixed { $x[$k] -= 1; return $x; }
