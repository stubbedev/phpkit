<?php

namespace CallableProperties;

interface Message {}

class Handlers
{
    /** @var array<int, \Closure(Message): bool> */
    protected static $skips = [];

    /** @var list<Message|(callable(Message): Message)> */
    private array $queue = [];

    /** @var array<string, array{encode: callable(string): ?string, decode: callable(?string): ?string}> */
    protected static array $codecs = [];

    /** @var array<int, callable> */
    private array $plain = [];

    public static function skipWhen(\Closure $when): void
    {
        static::$skips[] = $when;
    }

    public function append(callable $handler): void
    {
        $this->queue[] = $handler;
        $this->plain[] = $handler;
    }

    /** @param callable(Message): Message $handler */
    public function described(callable $handler): void
    {
        $this->queue[] = $handler;
    }

    public static function register(string $name, callable $encode, callable $decode): void
    {
        self::$codecs[$name] = ['encode' => $encode, 'decode' => $decode];
    }

    /** @return array<mixed> */
    public function all(): array
    {
        return [self::$skips, $this->queue, self::$codecs, $this->plain];
    }
}

class Node
{
    /** @var array<Node|(callable(): \Generator<int, Node>)> */
    private array $children = [];

    public function add(self|string|callable $node): void
    {
        if (\is_string($node)) {
            $node = new self();
        }
        $this->children[] = $node;
    }

    /** @return array<Node|(callable(): \Generator<int, Node>)> */
    public function children(): array
    {
        return $this->children;
    }
}

function kind(callable $callback): string
{
    if (\is_string($callback)) {
        return $callback;
    }
    if (\is_array($callback)) {
        return 'method';
    }

    return $callback::class;
}
