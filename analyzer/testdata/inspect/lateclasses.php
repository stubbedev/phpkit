<?php

namespace App\Lateclasses;

abstract class Shape
{
    public static function given(bool $whole): ?static
    {
        $shape = $whole ? new Square() : new Circle();

        return $shape instanceof static ? $shape : null;
    }

    public static function takes(Square $square, Blob $blob): string
    {
        if ($square instanceof static) {
            return 'square';
        }

        return $blob instanceof static ? 'blob' : 'neither';
    }

    public static function make(): ?static
    {
        $made = new Blob();

        return $made instanceof static ? $made : null;
    }
}

class Blob extends Shape
{
}

final class Square extends Shape
{
    public static function own(self $square): bool
    {
        return $square instanceof static;
    }
}

final class Circle extends Shape
{
}

Circle::given(true);
Circle::given(false);
Square::takes(new Square(), new Blob());
Circle::takes(new Square(), new Blob());
Blob::takes(new Square(), new Blob());
Circle::make();
Blob::make();
Square::own(new Square());
