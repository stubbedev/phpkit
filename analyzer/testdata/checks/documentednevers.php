<?php
namespace DocumentedNevers;
/** @param callable(): never $c */
function cb(callable $c): int { $c(); return 'x'; }
/** @param \Closure(): never $c */
function cl(\Closure $c): int { $c(); return 'x'; }
function stops(): never { exit(1); }
function returns(): int { return 1; }
function a(): int { return cb(function (): void {}); }
function b(): int { return cb(fn(): int => 1); }
function c(): int { return cb(function () {}); }
function d(): int { return cb('DocumentedNevers\returns'); }
function e(): int { return cb(returns(...)); }
function f(): int { return cl(fn(): int => 1); }
function g(): int { return cb(function (): never { exit(1); }); }
function h(): int { return cb(stops(...)); }
function i(): int { return cb('DocumentedNevers\stops'); }
function j(): int { return cb(fn() => throw new \LogicException()); }
function k(): int { return cb(function () { exit(1); }); }
/** @param callable(): string $c */
function str(callable $c): void {}
function l(): void { str(fn(): int => 1); }
class T { /** @return never */ public function stop() { exit(1); } }
class U2 extends T { public function stop(): void {} }
class U5 extends T { public function stop(): int { return 1; } }
class U6 extends T { public function stop(): never { exit(2); } }
class U7 extends T { public function stop(): void { exit(2); } }
/** @template T
 * @param callable(): T $c
 * @return T */
function gen(callable $c): mixed { return $c(); }
function n(): void { cb(fn(): mixed => $GLOBALS['x']); }
/** @param array<never, never> $e */
function o(array $e): void { array_map(fn(int $x): int => $x, $e); array_walk($e, function () {}); }
