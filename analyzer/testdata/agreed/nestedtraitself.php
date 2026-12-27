<?php

namespace Agreed\NestedTraitSelf;

interface Named
{
    public function name(): string;
}

trait Inner
{
    public function nameOf(): string
    {
        /** @var Named $held */
        $held = $this->held();

        return $held->name();
    }
}

trait Outer
{
    use Inner;

    protected function held(): self
    {
        return $this;
    }

    public function name(): string
    {
        return 'a';
    }
}

final class Item implements Named
{
    use Outer;
}
