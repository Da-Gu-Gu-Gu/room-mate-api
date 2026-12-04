ALTER TABLE tasks
    DROP CONSTRAINT tasks_frequency_check,
    ADD CONSTRAINT tasks_frequency_check CHECK (frequency IN ('daily', 'weekly', 'monthly'));
