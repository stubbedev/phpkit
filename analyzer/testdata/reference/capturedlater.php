<?php
namespace CapturedLater;
function viaGenerator(): string { $n = 1; $g = (function () use (&$n) { yield 1; $n = 2; yield 2; })(); $g->current(); $n = 1; $g->next(); return $n === 1 ? 'one' : 'other'; }
function viaLoop(): string { $n = 1; $g = (function () use (&$n) { yield 1; $n = 2; yield 2; })(); $n = 1; foreach ($g as $x) { echo $x; } return $n === 1 ? 'one' : 'other'; }
function viaArray(): string { $n = 1; $g = (function () use (&$n) { yield 1; $n = 2; yield 2; })(); $n = 1; iterator_to_array($g); return $n === 1 ? 'one' : 'other'; }
/** @return \Generator<int> */
function writes(int &$n): \Generator { yield 1; $n = 2; yield 2; }
function viaParam(): string { $n = 1; $g = writes($n); $g->current(); $n = 1; $g->next(); return $n === 1 ? 'one' : 'other'; }
function viaParamLoop(): string { $n = 1; $n2 = 0; foreach (writes($n) as $x) { $n2 = $n; } return $n === 1 ? 'one' : 'other'; }
function viaAlias(): string { $n = 1; $g = (function () use (&$n) { yield 1; $n = 2; yield 2; })(); $h = $g; $n = 1; foreach ($h as $x) { echo $x; } return $n === 1 ? 'one' : 'other'; }
final class Steps
{
    private int $at = 0;

    public function __construct(private \Closure $f)
    {
    }

    public function next(): void
    {
        $this->at++;
        ($this->f)();
    }
}
function viaHolder(): string { $n = 1; $s = new Steps(function () use (&$n): void { $n = 2; }); $n = 1; $s->next(); return $n === 1 ? 'one' : 'other'; }
function onlyReads(): string { $n = 1; $g = (function () use (&$n) { yield $n; })(); $n = 1; $g->current(); return $n === 1 ? 'one' : 'other'; }
function notCalled(): string { $n = 1; $f = function () use (&$n): void { $n = 2; }; $n = 1; $was = $n === 1 ? 'one' : 'other'; $f(); return $was; }
function calledItself(): string { $n = 1; $f = function () use (&$n): void { $n = 2; }; $n = 1; $f(); return $n === 1 ? 'one' : 'other'; }

class Linked
{
    /** @var array<mixed> */
    private array $listeners = [];
    /** @var array<mixed> */
    private array $optimized = [];

    /** @return array<mixed> */
    public function optimize(string $event): array
    {
        $this->optimized[$event] = [];
        foreach ($this->listeners[$event] as &$listeners) {
            foreach ($listeners as &$listener) {
                $closure = &$this->optimized[$event][];
                if (is_array($listener)) {
                    $closure = static function (mixed ...$args) use (&$listener, &$closure): void {
                        ($closure = $listener(...))(...$args);
                    };
                } else {
                    $closure = $listener(...);
                }
            }
        }

        return $this->optimized[$event];
    }
}
