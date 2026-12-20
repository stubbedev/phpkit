<?php

namespace App\CalledMethods;

trait Opening
{
    private function connect(): void
    {
        $this->socket = new Socket();
    }

    private function disconnect(): void
    {
        $this->socket = null;
    }

    public function reconnect(): void
    {
        $this->socket = null;
        $this->connect();
        $this->socket->send();
    }
}

trait Muting
{
    public function mute(): void
    {
        $this->socket = null;
    }
}

trait Unsetting
{
    public function mute(): void
    {
        unset($this->socket);
    }
}
