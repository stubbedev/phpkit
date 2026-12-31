<?php

namespace Uses\Spared;

final class Handle
{
    public function __destruct()
    {
        echo 'closed';
    }
}

final class Holder
{
    public Handle $first;

    public Handle $other;

    public function swap(Handle $next): Handle
    {
        $old = $this->first;
        $this->first = $next;

        return $old;
    }
}
