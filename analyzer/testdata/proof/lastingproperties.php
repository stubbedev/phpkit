<?php
declare(strict_types=1);
namespace LastingProperties;
interface Clock { public function now(): int; }
final class Tick implements Clock { private int $t = 0; public function now(): int { return ++$this->t; } }
final class Made
{
    private Clock $clock;
    private Clock $other;
    private ?Clock $lazy = null;
    /** @var array<string, Clock> */
    private array $cache = [];
    /** @var array<string, Clock> */
    private static array $shared = [];
    private ?Clock $reset = null;
    /** @var array<string, Clock> */
    private array $cleared = [];
    public function __construct(Clock $clock) { $this->clock = $clock; $this->other = $clock; }
    public function lazy(): int { $this->lazy = new Tick(); $this->clock->now(); $this->run(); return $this->lazy->now(); }
    private function run(): void { $this->other = new Tick(); }
    public function memo(string $k): Clock { if (!isset($this->cache[$k])) { $this->cache[$k] = $this->make(); } return $this->cache[$k]; }
    public function memoStatic(string $k): Clock { if (!isset(self::$shared[$k])) { self::$shared[$k] = $this->make(); } return self::$shared[$k]; }
    public function made(): Clock { $this->lazy ??= $this->make(); $this->clock->now(); return $this->lazy; }
    private function make(): Clock { return new Tick(); }
    public function resets(): Clock { if ($this->reset === null) { $this->reset = $this->make(); } $this->clock->now(); return $this->reset; }
    public function clear(): void { $this->reset = null; $this->cleared = []; }
    public function memoCleared(string $k): Clock { if (!isset($this->cleared[$k])) { $this->cleared[$k] = $this->make(); } $this->clock->now(); return $this->cleared[$k]; }
}

/** A class of which some code may still take the value away. */
final class Loses
{
    private ?Tick $byCopy = null;
    private ?Tick $byOther = null;
    private ?Tick $byReference = null;
    private ?Tick $byLoop = null;
    private ?Tick $byCall = null;
    private ?Tick $byClosure = null;
    private ?Tick $byUnset = null;
    private ?Tick $byParameter = null;
    protected ?Tick $byFamily = null;

    public function copied(Clock $clock): Tick { $this->byCopy = new Tick(); $clock->now(); return $this->byCopy; }
    public function withoutCopy(): self { $new = clone $this; $new->byCopy = null; return $new; }

    public function other(Clock $clock): Tick { $this->byOther = new Tick(); $clock->now(); return $this->byOther; }
    public function clearOther(self $other): void { $other->byOther = null; }

    public function reference(Clock $clock): Tick { $this->byReference = new Tick(); $clock->now(); return $this->byReference; }
    public function &handed(): ?Tick { return $this->byReference; }

    public function loop(Clock $clock): Tick { $this->byLoop = new Tick(); $clock->now(); return $this->byLoop; }
    /** @param list<?Tick> $ticks */
    public function clearLoop(array $ticks): void { foreach ($ticks as $this->byLoop) { continue; } }

    public function call(Clock $clock): Tick { $this->byCall = new Tick(); $clock->now(); return $this->byCall; }
    public function clearCall(): void { $this->clears($this->byCall); }
    private function clears(?Tick &$tick): void { $tick = null; }

    public function closure(Clock $clock): Tick { $this->byClosure = new Tick(); $clock->now(); return $this->byClosure; }
    public function clearLater(): \Closure { return function (): void { $this->byClosure = null; }; }

    public function unset(Clock $clock): Tick { $this->byUnset = new Tick(); $clock->now(); return $this->byUnset; }
    public function clearUnset(): void { unset($this->byUnset); }

    public function parameter(Clock $clock): Tick { $this->byParameter = new Tick(); $clock->now(); return $this->byParameter; }
    public function setParameter(?Tick $tick): void { $this->byParameter = $tick; }

    public function family(Clock $clock): Tick { $this->byFamily = new Tick(); $clock->now(); return $this->byFamily; }
}

final class Remakes
{
    private ?Tick $tick = null;

    public function __construct() { $this->tick = null; }
    public function again(): void { $this->__construct(); }
    public function made(Clock $clock): Tick { $this->tick = new Tick(); $clock->now(); return $this->tick; }
}

final class ThroughVariables
{
    private ?Tick $chosen = null;
    private ?Tick $swapped = null;
    private ?Tick $emptied = null;
    private ?Tick $preset = null;

    public function chosen(Clock $clock): Tick { $this->chosen = new Tick(); $clock->now(); return $this->chosen; }
    public function choose(bool $again): void { $tick = new Tick(); $tick = $again ? $tick : new Tick(); $this->chosen = $tick; }

    public function swapped(Clock $clock): Tick { $this->swapped = new Tick(); $clock->now(); return $this->swapped; }
    public function swap(bool $again): void { $a = new Tick(); $b = $a; while ($again) { $a = $b; $b = $a; $again = false; } $this->swapped = $b; }

    public function emptied(Clock $clock): Tick { $this->emptied = new Tick(); $clock->now(); return $this->emptied; }
    public function empties(bool $again): void { $a = null; $b = $a; while ($again) { $a = $b; $b = $a; $again = false; } $this->emptied = $b; }

    public function preset(Clock $clock): Tick { $this->preset = new Tick(); $clock->now(); return $this->preset; }
    public function resets(Tick $tick = null): void { $this->preset = $tick; }
}

final class Crowded
{
    private ?Tick $p0 = null;
    private ?Tick $p1 = null;
    private ?Tick $p2 = null;
    private ?Tick $p3 = null;
    private ?Tick $p4 = null;
    private ?Tick $p5 = null;
    private ?Tick $p6 = null;
    private ?Tick $p7 = null;
    private ?Tick $p8 = null;
    private ?Tick $p9 = null;
    private ?Tick $p10 = null;
    private ?Tick $p11 = null;
    private ?Tick $p12 = null;
    private ?Tick $p13 = null;
    private ?Tick $p14 = null;
    private ?Tick $p15 = null;
    private ?Tick $p16 = null;
    private ?Tick $p17 = null;

    public function crowded(Clock $clock): Tick
    {
        $this->p0 = new Tick();
        $this->p1 = new Tick();
        $this->p2 = new Tick();
        $this->p3 = new Tick();
        $this->p4 = new Tick();
        $this->p5 = new Tick();
        $this->p6 = new Tick();
        $this->p7 = new Tick();
        $this->p8 = new Tick();
        $this->p9 = new Tick();
        $this->p10 = new Tick();
        $this->p11 = new Tick();
        $this->p12 = new Tick();
        $this->p13 = new Tick();
        $this->p14 = new Tick();
        $this->p15 = new Tick();
        $this->p16 = new Tick();
        $this->p17 = new Tick();
        $clock->now();

        return rand() > 5 ? $this->p3 : $this->p17;
    }
}
