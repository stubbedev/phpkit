<?php

$destroyed = 0;
$inner = new class($destroyed) implements \SessionHandlerInterface {
    public function __construct(private int &$destroyed) {}

    public function open(string $path, string $name): bool
    {
        return true;
    }

    public function close(): bool
    {
        return true;
    }

    public function read(string $id): string|false
    {
        return '';
    }

    public function write(string $id, string $data): bool
    {
        return true;
    }

    public function destroy(string $id): bool
    {
        $this->destroyed++;

        return true;
    }

    public function gc(int $max_lifetime): int|false
    {
        return 0;
    }
};
$handler = new \Symfony\Component\HttpFoundation\Session\Storage\Handler\StrictSessionHandler($inner);

return $handler->destroy('a') && $destroyed === 1;
