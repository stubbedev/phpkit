<?php

namespace App\Unknown;

final class Loader
{
    private ?\Missing\Parser $parser = null;

    public function load(): mixed
    {
        $this->parser ??= new \Missing\Parser();
        return $this->parser->parse();
    }
}
