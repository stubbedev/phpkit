<?php

namespace Inspect;

final class Resolved
{
}

final class Other
{
}

final class Repo
{
    public function find(): int
    {
        return 1;
    }
}

final class Uninferred
{
    private $repo;

    public function __construct()
    {
        $this->repo = new Repo();
    }

    public function declared(): string
    {
        return Resolved::class;
    }

    public function untyped()
    {
        $class = Resolved::class;
        if (rand(0, 1)) {
            $class = Other::class;
        }
        return $class;
    }

    public function reads(): void
    {
        $declared = $this->declared();
        $untyped = $this->untyped();
        $repo = $this->repo;
    }
}
