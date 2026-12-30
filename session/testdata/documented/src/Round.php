<?php

namespace App;

/** {@inheritDoc} */
abstract class Round implements Shape
{
    /** @var float Half of the width. */
    protected $radius = 1.0;

    /**
     * @param string $name What it is called.
     * @param int $edges
     */
    public function __construct(
        public string $name,
        /** How many edges it has. */
        public int $edges = 0,
    ) {}

    /**
     * Like others: {@inheritDoc} And round.
     *
     * @param float $scale A scale of its own.
     */
    public function area(float $scale, bool $round): float { return 1; }

    /** Of this class only. */
    private function hidden(): void {}
}
