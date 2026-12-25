<?php

use Symfony\Component\Console\Input\ArrayInput;
use Symfony\Component\Console\Output\BufferedOutput;
use Symfony\Component\Uid\Command\GenerateUlidCommand;

$dated = new class extends DateTimeImmutable {
    private bool $asked = false;

    public function __toString(): string
    {
        if (!$this->asked) {
            $this->asked = true;

            throw new Exception('not yet');
        }

        return 'a date after all';
    }
};
$rejected = static function (mixed $time): bool {
    $output = new BufferedOutput();
    $command = new GenerateUlidCommand();

    return $command->run(new ArrayInput(['--time' => $time]), $output) === 1 && str_contains($output->fetch(), 'Invalid timestamp');
};
foreach ([new DateTimeImmutable(), new class extends DateTimeImmutable {}] as $time) {
    try {
        $rejected($time);

        return false;
    } catch (TypeError $error) {
        if (!str_starts_with($error->getMessage(), 'DateTimeImmutable::__construct()')) {
            return false;
        }
    }
}

return $rejected('no date at all') && $rejected($dated) && $dated instanceof Stringable;
