<?php

namespace Twins;

class Seventh extends Tool
{
    use Serves;

    protected string $label = 'seventh';

    protected function handle(string $input): string
    {
        return $this->plain($input);
    }
}
