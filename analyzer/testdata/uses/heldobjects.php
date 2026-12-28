<?php

namespace Uses\Held;

final class File
{
    public function __construct(private string $path) {}

    public function __destruct() { echo $this->path; }
}

final class Box
{
    /** @var list<File> */
    private array $files = [];

    public function __construct(File $file) { $this->files[] = $file; }
}

final class Room
{
    public function __construct(public Box $box, public ?Room $next = null) {}
}

class Open
{
    public int $n = 0;
}

final class Closed extends Open
{
    public ?File $file = null;
}

final class Any
{
    public mixed $any = null;
}

final class Dates
{
    public ?\DateTimeImmutable $at = null;

    public ?Open $open = null;
}

function letsGo(): void { new Room(new Box(new File('a'))); }

function holds(): int
{
    $room = new Room(new Box(new File('a')));

    return $room->next === null ? 1 : 2;
}

function overwrites(Room $room): void
{
    $box = new Box(new File('b'));
    $box = null;
    unset($room);
}

function heldOpen(): void { $open = new Open(); }

function heldGiven(Open $open): void { $n = $open->n; }

function heldAny(): void { $any = new Any(); }

function heldDates(): void { $dates = new Dates(); }

/** @param File|\Nowhere\Missing $file */
function heldEither(object $file): void { $file = null; }

/** @param array<string, mixed> $all */
function heldInArrays(array $all, File $file): int
{
    $all['file'] = [$file];

    return count($all);
}

function closureCalled(): int { $f = fn(): int => lone(1); return $f(); }

function closureOverHeld(): int
{
    $held = new File('');
    $f = function () use ($held): int { return $held === null ? 1 : 2; };

    return $f();
}

function closureEither(bool $b): int { $f = null; if ($b) { $f = fn(): int => 1; } else { $f = lone(...); } return $f(1); }

function closureKeeping(): void { $f = function (): void { static $kept; $kept = new File(''); }; $f(); }

function closureReferring(): void { $x = 1; $f = function () use (&$x): void { $x = new File(''); }; $f(); }

/** @param \Closure(): int $f */
function closureGiven(\Closure $f): int { return 1; }

/** @return \Closure(): bool */
function closureMade(): \Closure { $held = new File(''); return fn(): bool => $held !== null; }

function closureDropped(): void { $f = closureMade(); }

function closureResult(): void { closureMade(); }

function closureOfClosure(): int { $f = fn(): int => 1; $g = fn(): int => $f(); $h = $g; return $h(); }

function lone(int $n): int { return $n; }
