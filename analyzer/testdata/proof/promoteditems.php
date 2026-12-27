<?php

namespace PromotedItems;

final class Settings
{
    /** @var array<string, mixed> */
    protected $data = [];

    /** @param list<string> $path */
    public function set(array $path, string $last, mixed $value): void
    {
        $current = &$this->data;
        foreach ($path as $key) {
            if (!isset($current[$key])) {
                $current[$key] = [];
            }
            if (!is_array($current[$key])) {
                throw new \LogicException();
            }
            $current = &$current[$key];
        }
        $current[$last] = $value;
    }
}
