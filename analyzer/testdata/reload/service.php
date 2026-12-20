<?php

namespace App\Reload;

final class Service
{
    public function update(): void
    {
    }
}

final class Consumer
{
    use Boots;

    public function run(): void
    {
        $this->boot();
        $this->service->update();
    }
}
