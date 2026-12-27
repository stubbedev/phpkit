<?php

namespace Undeclared\Renamed;

trait Fills
{
    public function fill(&$value)
    {
        $value = 'x';
    }

    public static function fillStatically(&$value)
    {
        $value = 'x';
    }
}

trait Renames
{
    use Fills {
        fill as filledFirst;
    }
}

final class Filler
{
    use Renames {
        filledFirst as filled;
        fillStatically as filledStatically;
    }
}

final class Passes
{
    private $passed = 1;
    private $passedStatically = 1;
    private $passedByOwnName = 1;

    public function pass(Filler $filler)
    {
        $filler->filled($this->passed);
        Filler::filledStatically($this->passedStatically);
        $filler->fill($this->passedByOwnName);
    }

    public function read()
    {
        $passed = $this->passed;
        $statically = $this->passedStatically;
        $own = $this->passedByOwnName;

        return [$passed, $statically, $own];
    }
}
