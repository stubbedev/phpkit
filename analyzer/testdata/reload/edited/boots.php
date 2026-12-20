<?php

namespace App\Reload;

trait Boots
{
    private ?Service $service = null;

    public function padding(): int
    {
        return 1;
    }

    private function boot(): void
    {
        $this->service = new Service();
    }
}
