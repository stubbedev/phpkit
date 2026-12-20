<?php

namespace App\CalledMethods;

class Pipe
{
    use Closing;

    private ?Socket $socket = null;

    public function sent(): void
    {
        $this->socket = new Socket();
        $this->shut();
        $this->socket->send();
    }
}

class Adapted
{
    use Closing {
        shut as halt;
    }

    private ?Socket $socket = null;

    private int $ticks = 0;

    public function kept(): void
    {
        $this->socket = new Socket();
        $this->tick();
        $this->socket->send();
    }

    protected function tick(): void
    {
        $this->ticks++;
    }
}
