<?php
namespace Agreed\Absentclasses;

/** @template T */
final class Promise
{
    /** @param T $adopted */
    public function __construct(public mixed $adopted) {}
}

final class Adapter
{
    /** @return \Absent\Future<mixed> */
    private function future(): object { return new \Absent\Future(); }

    private function observe(\Absent\Future $future): void { echo $future::class; }

    public function then(): void { $this->observe($this->future()); }

    public function given(\Absent\Future $future): void { $this->bound($future); }

    /** @param \Absent\Future<int> $future */
    private function bound(\Absent\Future $future): void { echo $future::class; }

    /** @return Promise<\Absent\Future<mixed>> */
    public function made(\Absent\Future $future): Promise { return new Promise($future); }

    public function other(\Absent\Other $future): void { $this->bound($future); }
}
