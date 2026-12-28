<?php

declare(strict_types=1);

namespace FunctionBodies;

final class Shelf
{
    public ?string $label = 'none';

    public function clear(): void
    {
        $this->label = null;
    }
}

final class Reader
{
    public function read(Shelf $shelf): void
    {
        $shelf->clear();
    }
}

function clearedByMethod(Shelf $shelf): void
{
    $reader = new Reader();
    $reader->read($shelf);
}

function clearedOutsideClass(Shelf $shelf): void
{
    $this->read($shelf);
}

function clearedByNoClass(Shelf $shelf): void
{
    self::read($shelf);
}

function clearedByItsProperty(Shelf $shelf): void
{
    $this->reader->read($shelf);
}

function labelAfterMethod(Shelf $shelf): bool
{
    $shelf->label = 'full';
    clearedByMethod($shelf);

    return $shelf->label === null;
}

function labelAfterUnknown(Shelf $shelf): bool
{
    $shelf->label = 'full';
    clearedOutsideClass($shelf);
    clearedByNoClass($shelf);
    clearedByItsProperty($shelf);

    return $shelf->label === null;
}
