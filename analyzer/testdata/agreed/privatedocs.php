<?php
namespace Agreed\Privatedocs;

class Consumer
{
    /**
     * @param string $action
     * @return string
     */
    private function start($action) { return $action; }

    /**
     * @param string $action
     * @return string
     */
    protected function stop($action) { return $action; }

    public function run(): string { return $this->start('a') . $this->stop('b'); }
}

class Relay extends Consumer
{
    protected function start($action) { return 1; }

    protected function stop($action) { return $action; }

    public function all(): void
    {
        $this->start(5);
        $this->stop(5);
        \Agreed\shown($this->stop('a'));
    }
}

trait Asks
{
    /** @param string $given */
    abstract private function ask($given): string;

    public function asked(): string { return $this->ask('a'); }
}

final class Answers
{
    use Asks;

    private function ask($given): string { return $given; }
}
