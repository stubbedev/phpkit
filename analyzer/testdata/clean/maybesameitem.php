<?php

namespace MaybeSameItem;

final class Writer
{
    /**
     * @param array<mixed> $value
     * @return array<int, array<mixed>>
     */
    private function read(array $value, int $length): array
    {
        return [$value];
    }

    /** @param array<mixed> $value */
    private function write(array $value, int $key, mixed $written): void
    {
        $value[1][$key] = $written;
    }

    /**
     * @template T of object
     * @param T|array<mixed> $target
     * @param-out ($target is array ? array<mixed> : T) $target
     */
    public function set(object|array &$target, bool $index, mixed $written): void
    {
        $value = [0 => $target, 1 => &$target];
        $values = $this->read($value, 3);
        $overwrite = true;
        try {
            for ($i = \count($values) - 1; 0 <= $i; --$i) {
                $value = $values[$i];
                unset($values[$i]);
                if ($overwrite && $index) {
                    if ($overwrite = !isset($value[1])) {
                        $reference = &$value[1];
                        $reference = $value[0];
                    }
                    $this->write($value, 1, $written);
                    if ($overwrite) {
                        $value[0] = $value[1];
                    }
                }
                $written = $value[0];
            }
        } catch (\TypeError $e) {
            throw $e;
        }
    }
}
