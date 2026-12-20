<?php

namespace App\Reload;

trait Boots
{
    private ?Service $service = null;

    private function boot(): void
    {
        $this->service = new Service();
    }
}
