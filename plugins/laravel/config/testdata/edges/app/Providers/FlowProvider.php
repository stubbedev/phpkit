<?php

namespace Edges\Providers;

use Illuminate\Support\ServiceProvider;
use RuntimeException;

class FlowProvider extends ServiceProvider
{
    private int $left = 3;

    private bool $enabled = false;

    private static string $mode = 'initial';

    public function register(): void
    {
        self::$mode = 'changed';
        $this->early(false);
        $this->early(true);
        $this->tried();
        $this->looped();
        $this->chosen(random_int(1, 2));
        $this->recursive(3);
        if (! $this->enabled || config('flow.nothing')) {
            config(['flow.enabled' => 'no']);
        } else {
            config(['flow.enabled' => 'yes']);
        }
        config(['flow.mode' => self::$mode]);
        $key = 'flow.key';
        $change = 'changed';
        $this->change($change);
        config([$key => 1, 'by.' . $change => 2]);
        $value = 'before';
        config(['flow.assigned' => $value, 'flow.later' => $value = 'after', 'flow.last' => $value]);
    }

    private function change(string &$key): void
    {
        $key = 'by_reference';
    }

    private function early(bool $stop): void
    {
        config(['flow.early' => $stop]);
        if ($stop) {
            return;
        }
        config(['flow.late' => true]);
    }

    private function tried(): void
    {
        try {
            config(['flow.try' => 'try']);
            $this->fail();
            config(['flow.try' => 'after']);
        } catch (RuntimeException) {
            config(['flow.caught' => true]);
        } finally {
            config(['flow.finally' => true]);
        }
    }

    private function fail(): void
    {
        if ($this->left > 0) {
            throw new RuntimeException('no');
        }
    }

    private function looped(): void
    {
        while ($this->left-- > 0) {
            config(['flow.loop' => $this->left, "flow.left{$this->left}" => true]);
        }
        foreach (['a', 'b', 'c'] as $name) {
            if ($name === 'b') {
                continue;
            }
            if ($name === 'c') {
                break;
            }
            config(["flow.each_{$name}" => true]);
        }
        for ($i = 0; $i < 2; $i++) {
            config(['flow.for' => $i]);
        }
    }

    private function chosen(int $which): void
    {
        switch ($which) {
            case 1:
                config(['flow.switch' => 'one']);
                break;
            default:
                config(['flow.switch' => 'other']);
        }
        match ($which) {
            1 => config(['flow.match' => 'one']),
            default => config(['flow.match' => 'other']),
        };
        $which === 1 ? config(['flow.ternary_one' => 1]) : config(['flow.ternary_other' => 1]);
        $which > 0 && config(['flow.and' => true]);
        $which > 0 || config(['flow.or' => true]);
    }

    private function recursive(int $depth): void
    {
        config(["flow.depth{$depth}" => true, 'flow.depth' => $depth]);
        if ($depth > 0) {
            $this->recursive($depth - 1);
        }
    }
}
