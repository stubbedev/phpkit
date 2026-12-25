<?php
namespace Agreed\Referencedvalues;
class U { } class W extends U { }
/** @param U $u */ function a1(&$u, object $o): void { $u = $o; }
/** @param int $u */ function a2(&$u, int|string $o): void { $u = $o; }
/** @param W $u */ function a3(&$u, U $o): void { $u = $o; }
/** @param U $u */ function a4(&$u, object|string $o): void { $u = $o; }
/** @param array<int> $u */ function a5(&$u, array $o): void { $u = $o; }
/** @param int<0, 5> $u */ function a6(&$u, int $o): void { $u = $o; }
/** @param W $u */ function a7(&$u, U|W $o, ?W $w): void { if (rand()) { $u = $o; } else { $u = $w; } }
/** @param callable $u */ function a8(&$u, string $o): void { $u = $o; }
/** @param non-empty-string $u */ function a9(&$u, string $o): void { $u = $o; }
/** @param array<string, int> $u
 * @param array<int> $o */ function a10(&$u, array $o): void { $u = $o; }
