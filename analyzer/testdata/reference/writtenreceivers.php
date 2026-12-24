<?php

namespace WrittenReceivers;

final class Holder
{
    /** @param \SplQueue<int> $queue */
    public function __construct(private \SplQueue $queue)
    {
    }

    public function drain(): void
    {
        while (!$this->queue->isEmpty()) {
            $this->queue->dequeue();
            if ($this->queue->isEmpty()) {
                echo 'done';
            }
        }
    }

    public function counted(): void
    {
        while (!$this->queue->isEmpty()) {
            echo $this->queue->count();
            if ($this->queue->isEmpty()) {
                echo 'never';
            }
        }
    }
}

/** @extends \SplQueue<int> */
final class Jobs extends \SplQueue
{
    public function drain(): void
    {
        while (!$this->isEmpty()) {
            $this->dequeue();
            if ($this->isEmpty()) {
                echo 'done';
            }
        }
    }

    public function counted(): void
    {
        while (!$this->isEmpty()) {
            echo $this->count();
            if ($this->isEmpty()) {
                echo 'never';
            }
        }
    }
}
