<?php

final class Settled
{
    public int $count = 0;

    /** @param Closure(): void $wait */
    public function __construct(private Closure $wait)
    {
    }

    public function run(): void
    {
        ($this->wait)();
    }
}

final class Waits
{
    private int $count = 0;

    public function add(): void
    {
        $this->count++;
    }

    public function started(): Settled
    {
        $settled = null;
        $settled = new Settled(function () use (&$settled): void {
            if ($settled !== null) {
                $settled->count++;
            }
        });
        $this->add();
        $this->count = 1;

        return $settled;
    }
}
