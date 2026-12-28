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
