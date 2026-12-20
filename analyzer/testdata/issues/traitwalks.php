<?php

namespace App\CalledMethods;

final class Pump
{
    use Opening;

    private ?Socket $socket = null;

    public function pumped(): void
    {
        $this->socket = null;
        $this->connect();
        $this->socket->send();
    }

    public function drained(): void
    {
        $this->socket = new Socket();
        $this->disconnect();
        $this->socket->send();
    }
}

final class Hose
{
    public function drained(): void
    {
        $this->socket = new Socket();
        $this->disconnect();
        $this->socket->send();
    }

    use Opening;

    private ?Socket $socket = null;
}

final class Tuner extends Station
{
    use Muting;

    private ?Socket $socket = null;

    public function play(): void
    {
        $this->open();
        $this->socket->send();
    }

    private function open(): void
    {
        $this->socket = new Socket();
    }
}

trait Draining
{
    private function drain(): void
    {
        $this->socket = null;
    }
}

final class Sink
{
    use Draining;

    private ?Socket $socket = null;

    public function drained(): void
    {
        $this->socket = new Socket();
        $this->drain();
        $this->socket->send();
    }
}

final class Amp extends Station
{
    use Unsetting;

    private ?Socket $socket = null;

    public function mute(): void
    {
        $this->socket = new Socket();
    }

    public function play(): void
    {
        $this->open();
        $this->socket->send();
    }

    private function open(): void
    {
        $this->socket = new Socket();
    }
}
