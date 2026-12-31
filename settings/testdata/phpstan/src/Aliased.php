<?php

namespace App;

final class Aliased
{
    /**
     * @param Name $name
     * @param Names $names
     */
    public function run(string $name, array $names): void
    {
        $names[$name]->lacking();
        $this->run(1, []);
    }
}
