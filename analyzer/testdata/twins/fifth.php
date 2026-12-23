<?php

namespace Twins;

class Fifth extends Tool
{
    use Serves;

    protected string $label = 'fifth';

    protected function handle(string $input): string
    {
        return $this->plain($input);
    }
}
