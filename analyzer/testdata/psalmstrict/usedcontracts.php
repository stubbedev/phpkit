<?php

namespace UsedContract;

interface MayBeEmpty
{
    /** @psalm-pure */
    public function isEmpty(): bool;
}

/** @psalm-pure */
function one(): int
{
    return 1;
}

abstract class Base
{
    /** @psalm-mutation-free */
    protected function shared(): int
    {
        return one();
    }
}

final class Holder extends Base implements MayBeEmpty
{
    use Empties;
}

final class Written implements MayBeEmpty
{
    #[\Override]
    public function isEmpty(): bool
    {
        return random_int(0, 1) === 1;
    }
}
