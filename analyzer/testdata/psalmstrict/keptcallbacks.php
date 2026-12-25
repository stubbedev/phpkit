<?php

namespace KeptCallbacks;

final class Reader
{
    /** @var (\Closure('out'|'err', string): bool)|null */
    private ?\Closure $callback = null;

    /** @param callable('out'|'err', string): bool $callback */
    public function assigned(callable $callback): void
    {
        $previous = $this->callback;
        $this->callback = static function (string $type, string $data) use ($previous, $callback): bool {
            $previous($type, $data);

            return $callback($type, $data);
        };
    }

    /**
     * @param callable('out'|'err', string): bool $callback
     *
     * @return callable('out'|'err', string): bool
     */
    public function returned(callable $callback): callable
    {
        return static function (string $type, string $data) use ($callback): bool {
            return $callback($type, $data);
        };
    }

    /** @param (callable(int): void)|null $callback */
    public function nullable(?callable $callback, ?int $maybe, int $sure): void
    {
        $callback($maybe);
        $callback($sure);
    }
}
