<?php

namespace Checks\UnusedNull;

use Exception;

final class Schema
{
    /** @var array<string, string> */
    private array $aliases = [];
    private ?string $algorithm;

    public function __construct(?string $a) { $this->algorithm = $a; }

    public function resolveAlias(string $role): ?string
    {
        $found = $this->aliases[$role] ?? null;
        while ($found !== null && $found !== $role) {
            $role = $found;
            $found = $this->aliases[$found] ?? null;
        }
        return $role;
    }

    private function algorithm(): ?string
    {
        if (null == $this->algorithm) {
            $this->algorithm = 'MD5';
        }
        return $this->algorithm;
    }

    private function strictly(): ?string
    {
        if (null === $this->algorithm) {
            $this->algorithm = 'MD5';
        }
        return $this->algorithm;
    }

    public function use(): string { return $this->algorithm() . $this->strictly(); }
}
final class Untyped
{
    /** @var array */
    private $aliases = [];
    /** @var string */
    private $algorithm;
    private $classes = [];

    public function resolveAlias(string $role): ?string
    {
        $found = $this->aliases[$role] ?? null;
        while ($found !== null && $found !== $role) {
            $role = $found;
            $found = $this->aliases[$found] ?? null;
        }
        return $role;
    }

    /** @return string */
    private function algorithm(): ?string
    {
        if (null == $this->algorithm) {
            $this->algorithm = 'MD5';
        }
        return $this->algorithm;
    }

    /** @return string */
    private function direct(): ?string
    {
        return 'MD5';
    }

    private function either(string $role): ?string
    {
        if (\array_key_exists($role, $this->classes)) {
            return $this->classes[$role];
        }
        return $this->classes[$role] ?? $this->aliases[$role] ?? throw new Exception;
    }

    private $plain;

    private function loosely(): ?string
    {
        if (null == $this->plain) {
            $this->plain = 'MD5';
        }
        return $this->plain;
    }

    private function unchecked(): ?string
    {
        return $this->plain;
    }

    public function use(): string
    {
        return $this->algorithm() . $this->direct() . $this->either('a') . $this->loosely() . $this->unchecked();
    }
}
