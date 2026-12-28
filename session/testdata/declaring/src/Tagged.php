<?php

namespace Shape;

/**
 * @property int $made
 * @property-read Tile $laid
 * @method int counted()
 * @method static Square cut(int $to)
 * @mixin Absent
 * @mixin Drawer
 */
class Tagged
{
    public function __get(string $name): mixed
    {
        return strlen($name);
    }

    public function __call(string $name, array $with): mixed
    {
        return $with;
    }
}
