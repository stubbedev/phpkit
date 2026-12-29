<?php

namespace App\Support;

use Illuminate\Contracts\Config\Repository;

class Tuner
{
    public function __construct(private Repository $config)
    {
    }

    public static function defaults(string $name): void
    {
        config(['tuned.static' => $name]);
    }

    public function tune(): void
    {
        $this->config->set('tuned.object', true);
        $this->config->set(['tuned.many' => 1, 'tuned.more' => 2]);
    }
}
