<?php

namespace PsalmStrict\OpenKeys;

final class Record
{
    public mixed $path = null;
    public mixed $host = null;

    public function restored(array $data): void
    {
        if (($data['path'] ?? null) instanceof \Stringable || is_object($data['host'] ?? null)) {
            throw new \BadMethodCallException();
        }

        $this->path = $data['path'];
        $this->host = $data['host'];
    }

    public function untested(array $data): void
    {
        $this->path = $data['path'];
    }

    public function compared(array $data): void
    {
        if (($data['path'] ?? null) === 5) {
            return;
        }

        $this->path = $data['path'];
    }

    public function found(array $data): void
    {
        if (is_string($data['path'] ?? null)) {
            $this->path = $data['path'];
        } elseif (($data['path'] ?? null) instanceof self) {
            $this->host = $data['path'];
        }
    }

    public function set(array $data): void
    {
        if (is_string($data['path'] ?? null)) {
            return;
        }
        if (isset($data['path'])) {
            $this->path = $data['path'];
        }
        $this->host = $data['path'] ?? null;
        $data['path'] = 1;
        $this->path = $data['path'];
    }

    public function replaced(array $data, array $other): void
    {
        if (is_string($data['path'] ?? null)) {
            return;
        }
        $data = $other;
        $this->path = $data['path'];
    }

    public function joined(array $data): void
    {
        if (is_string($data['path'] ?? null)) {
            $this->host = 1;
        }
        $this->path = $data['path'];
    }
}
