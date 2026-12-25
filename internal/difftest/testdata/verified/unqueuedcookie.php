<?php

final class QueuedCookies
{
    /** @var array<string, array<string, string>> */
    private array $queued = ['kept' => ['/' => 'a', '/b' => 'b'], 'last' => ['/' => 'c']];

    /** @return array<string, array<string, string>> */
    public function unqueue(string $name, string $path): array
    {
        unset($this->queued[$name][$path]);

        if (empty($this->queued[$name])) {
            unset($this->queued[$name]);
        }

        return $this->queued;
    }
}

return (new QueuedCookies)->unqueue('absent', '/') === (new QueuedCookies)->unqueue('absent', '/b')
    && !array_key_exists('last', (new QueuedCookies)->unqueue('last', '/'));
