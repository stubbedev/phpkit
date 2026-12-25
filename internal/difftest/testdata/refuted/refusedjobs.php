<?php

$batch = new class extends Illuminate\Bus\Batch {
    public bool $deleted = false;

    public function __construct()
    {
    }

    public function add($jobs)
    {
        throw new LogicException('refused');
    }

    public function delete()
    {
        $this->deleted = true;
    }
};
$pending = new Illuminate\Bus\PendingBatch(new Illuminate\Container\Container(), new Illuminate\Support\Collection());
try {
    (new ReflectionMethod($pending, 'dispatchExistingBatch'))->invoke($pending, $batch);
} catch (LogicException $refused) {
    return $batch->deleted && $refused->getMessage() === 'refused';
}

return false;
