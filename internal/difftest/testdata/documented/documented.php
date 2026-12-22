<?php

namespace Sample;

final class Documented
{
    /**
     * The values it was given.
     *
     * @var list<Absent>
     */
    public array $values = [];

    /**
     * Counts what it was given.
     *
     * @param list<int> $given
     *
     * @return Missing
     */
    public function counted(array $given)
    {
        return count($given);
    }
}
