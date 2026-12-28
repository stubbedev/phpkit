<?php

namespace Shape;

/**
 * @phpstan-import-type Size from Figure
 * @property-read Tile $first
 * @method Square second(int $at)
 * @mixin Drawer
 */
class Album
{
    /** @var array<string, Square> */
    private array $kept = [];

    /** @param Size $size */
    public function fit(array $size): int
    {
        return $size['wide'] + $this->first->area() + $this->second(1)->area();
    }

    public function keep(Square $square): static
    {
        $this->kept[$square->name] = $square;

        return $this;
    }

    public function shown(): string
    {
        return $this->first->draw('c') . $this->opened();
    }

    public function __get(string $name): mixed
    {
        return $this->kept[$name] ?? null;
    }

    public function __call(string $name, array $with): mixed
    {
        return $with;
    }
}
