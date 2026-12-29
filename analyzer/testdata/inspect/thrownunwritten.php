<?php

namespace ThrownUnwritten;

final class Container
{
    /** @var list<\Closure(): string> */
    private array $kept = [];

    /** @param \Closure(): string $later */
    private function keep(\Closure $later): void
    {
        $this->kept[] = $later;
    }

    /** @param array<string, string> $made */
    private function resolve(string $id, array &$made): string
    {
        $made['resolved'] = $id;
        return $id;
    }

    /** @param ?array<string, string> $made */
    private function get(string $id, ?array &$made): string
    {
        if (count($this->kept) > 1) {
            $made = null;
        }
        return $made[$id] ?? throw new \LogicException($id);
    }

    public function create(string $id, array &$made): ?array
    {
        $this->keep(function () use ($id, &$made) {
            return $this->resolve($id, $made);
        });
        try {
            $this->get($id, $made);
            $this->get($id, $made);
        } catch (\LogicException $e) {
            unset($made[$id]);
            return $made;
        }
        return [];
    }
}

$made = ['b' => 'made'];
$container = new Container();
var_dump($container->create('a', $made));
var_dump($container->create('a', $made));
