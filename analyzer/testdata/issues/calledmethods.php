<?php

namespace App\CalledMethods;

final class Socket
{
    public function send(): void
    {
    }
}

class Client
{
    private ?Socket $socket = null;

    public function sometimes(bool $open): void
    {
        $this->maybeOpen($open);
        $this->socket->send();
    }

    public function closed(): void
    {
        $this->socket = new Socket();
        $this->closeThrough();
        $this->socket->send();
    }

    public function overridable(): void
    {
        $this->open();
        $this->socket->send();
    }

    public function guarded(): void
    {
        $this->ensureOpen();
        $this->socket->send();
    }

    private function maybeOpen(bool $open): void
    {
        if ($open) {
            $this->socket = new Socket();
        }
    }

    private function closeThrough(): void
    {
        $this->close();
    }

    private function close(): void
    {
        $this->socket = null;
    }

    protected function open(): void
    {
        $this->socket = new Socket();
    }

    private function ensureOpen(): void
    {
        if ($this->socket === null) {
            throw new \RuntimeException();
        }
    }
}

class Notifier
{
    protected ?Socket $socket = null;

    private ?Socket $owned = null;

    private int $sent = 0;

    public function notify(): void
    {
        $this->socket = new Socket();
        $this->owned = new Socket();
        $this->count();
        $this->socket->send();
        $this->owned->send();
    }

    protected function count(): void
    {
        $this->sent++;
    }
}

final class Relay
{
    private ?Socket $socket = null;

    public function opened(): void
    {
        $this->open();
        $this->socket->send();
    }

    public function escaped(): void
    {
        $this->socket = new Socket();
        $this->escape();
        $this->socket->send();
    }

    private function open(): void
    {
        $this->socket = new Socket();
    }

    private function escape(): void
    {
        dispatch();
    }

    private function arm(): void
    {
        $reset = fn () => $this->socket = null;
    }
}

function dispatch(): void
{
}

trait Closing
{
    protected function shut(): void
    {
        $this->socket = null;
    }
}

class Dialer
{
    private ?Socket $socket = null;

    public function redialed(): void
    {
        $this->socket = new Socket();
        $this->redial();
        $this->socket->send();
    }

    protected function redial(): void
    {
        Dialer::hangUp();
    }

    private function hangUp(): void
    {
        $this->socket = null;
    }
}

class Station
{
    public function tune(): void
    {
    }

    public function mute(): void
    {
    }
}

final class Radio extends Station
{
    private ?Socket $socket = null;

    public function tune(): void
    {
        $this->socket = new Socket();
    }

    public function mute(): void
    {
        Radio::silence();
    }

    public function tuned(): void
    {
        $this->tune();
        $this->socket->send();
    }

    private function silence(): void
    {
        $this->socket = null;
    }
}
