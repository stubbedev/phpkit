<?php

namespace App\CalledForEffect;

trait Named
{
    public string $name = 'line';
}

trait Described
{
    use Named;
}

final class Connection
{
    use Described;

    private bool $open = true;

    public function __construct(private bool $fails)
    {
    }

    public function close(): void
    {
        $this->open = false;
    }

    private function isOpen(): bool
    {
        return $this->open;
    }

    private function send()
    {
        if ($this->fails) {
            $this->close();
        }
    }

    private function sendStating(): void
    {
        if ($this->fails) {
            $this->close();
        }
    }

    public function used(): string
    {
        if (!$this->isOpen()) {
            return 'closed';
        }
        $this->send();

        return $this->isOpen() ? 'open' : 'closed on the way';
    }

    public function stated(): string
    {
        if (!$this->isOpen()) {
            return 'closed';
        }
        $this->sendStating();

        return $this->isOpen() ? 'open' : 'closed on the way';
    }
}

(new Connection(true))->used();
(new Connection(false))->used();
(new Connection(true))->stated();
