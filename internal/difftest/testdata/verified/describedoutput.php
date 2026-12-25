<?php

abstract class Described
{
    protected SplFileObject $output;

    public function describe(SplFileObject $output): void
    {
        $this->output = $output;
        $this->describeName();
    }

    abstract protected function describeName(): void;
}

class DescribedText extends Described
{
    public function describeName(): void
    {
        $this->output->fwrite('name');
    }
}
