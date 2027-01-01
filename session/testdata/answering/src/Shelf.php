<?php

namespace Answering;

abstract class Shelf
{
    public ?string $label = null;
    public int $held = 0;

    public function holds(): int
    {
        /* holds */
        $this->held++;

        return $this->held;
    }
}

final class Shelf1 extends Shelf
{
}

final class Shelf2 extends Shelf
{
}

final class Shelf3 extends Shelf
{
}

final class Shelf4 extends Shelf
{
}

final class Shelf5 extends Shelf
{
}

final class Shelf6 extends Shelf
{
}

final class Shelf7 extends Shelf
{
}

final class Shelf8 extends Shelf
{
}

final class Shelf9 extends Shelf
{
}

final class Shelf10 extends Shelf
{
}

final class Shelf11 extends Shelf
{
}

final class Shelf12 extends Shelf
{
}

final class Shelf13 extends Shelf
{
}

final class Shelf14 extends Shelf
{
}

final class Shelf15 extends Shelf
{
}

final class Shelf16 extends Shelf
{
}

final class Shelf17 extends Shelf
{
}

final class Shelf18 extends Shelf
{
}

final class Shelf19 extends Shelf
{
}

final class Shelf20 extends Shelf
{
}
