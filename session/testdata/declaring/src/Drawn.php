<?php

namespace Shape;

interface Drawn extends Named
{
    const PEN = 'black';

    /**
     * @return non-empty-string
     * @throws Broken
     */
    public function draw(string $with, int $times = 1): string;
}
