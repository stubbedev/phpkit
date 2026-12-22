<?php

namespace UnusedConstructors;

interface Made
{
    public function __construct(int $dictated);
}

class Implementing implements Made
{
    public function __construct(int $dictated)
    {
    }
}

#[\Attribute]
class Marker
{
    public function __construct(int $unread)
    {
    }
}

class Plain
{
    private int $kept;

    public function __construct(
        int $kept,
        private int $promoted,
        int $unread,
    ) {
        $this->kept = $kept + $this->promoted;
    }

    public function kept(int $ignored): int
    {
        return $this->kept;
    }
}

class Reading
{
    public function __construct(int $all)
    {
        echo \count(\func_get_args());
    }
}
