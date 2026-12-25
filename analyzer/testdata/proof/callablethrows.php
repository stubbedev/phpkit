<?php
namespace CallableThrows;

/** @throws \RuntimeException */
function declared(int $n): int { if ($n > 1) { throw new \RuntimeException('x'); } return $n; }
/** @throws \ValueError */
function errs(int $n): int { if ($n > 1) { throw new \ValueError('x'); } return $n; }
final class Invoked
{
    /** @throws \RuntimeException */
    public function __invoke(int $n): int { throw new \RuntimeException('x'); }
    /** @throws \RuntimeException */
    public static function stat(int $n): int { throw new \RuntimeException('x'); }
    /** @throws \RuntimeException */
    public function own(int $n): int { throw new \RuntimeException('x'); }
}
/** @param callable(int): int $c */
function run(callable $c): int { return $c(5); }
final class Bus
{
    /** @var list<callable(int): int> */
    private array $on = [];
    /** @param callable(int): int $c */
    public function on(callable $c): void { $this->on[] = $c; }
    /** @param callable(int): int $c
     * @param-immediately-invoked-callable $c */
    public function now(callable $c): int { return $c(5); }
    public function fire(): void { foreach ($this->on as $c) { echo $c(5); } }
}
/** @return array<int> */
function m1(): array { return array_map(declared(...), [5]); }
/** @return array<int> */
function m2(): array { return array_map('CallableThrows\declared', [5]); }
/** @return array<int> */
function m3(): array { return array_map([Invoked::class, 'stat'], [5]); }
/** @return array<int> */
function m4(Invoked $i): array { return array_map($i, [5]); }
/** @return array<int> */
function m5(Invoked $i): array { return array_map([$i, 'own'], [5]); }
/** @return array<int> */
function m6(Invoked $i): array { return array_map($i->own(...), [5]); }
function r1(): int { return run(declared(...)); }
function r2(): int { return (new Bus())->now(declared(...)); }
function r3(): void { $b = new Bus(); $b->on(errs(...)); $b->fire(); }
function d1(): int { $f = declared(...); return $f(5); }
function d2(): int { return 'CallableThrows\declared'(5); }
function d3(): int { return [Invoked::class, 'stat'](5); }
function d4(Invoked $i): int { return $i(5); }
function d5(Invoked $i): int { return [$i, 'own'](5); }
function d6(Invoked $i): int { return call_user_func($i, 5); }
function d7(Invoked $i): int { $f = $i->own(...); return $f(5); }
/** @return array<int> */
function c1(): array { try { return array_map(declared(...), [5]); } catch (\RuntimeException) { return []; } }
/** @return array<int> 
 * @throws \RuntimeException */
function c2(): array { return array_map(declared(...), [5]); }
/** @return array<int> */
function c3(): array { return array_map(abs(...), [5]); }
function c4(): int { try { return run(errs(...)); } catch (\ValueError) { return 1; } }
