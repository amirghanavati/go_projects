# go_projects

Intermediate and advanced Go tutorials, exercises, and hands-on projects.

| Section | Topics |
| --- | --- |
| [Intermediate](intermediate/) | Package design, error handling, testing, file I/O, and HTTP |
| [Advanced](advanced/) | Concurrency, service design, profiling, and optimization |
| [Projects](projects/) | Applications that put several Go concepts into practice |

## Adding exercises and solutions

1. Write the exercise prompt in a `README.md` at `<level>/<topic>/<slug>/`. For a project, use `projects/<slug>/`. Use lowercase English names with hyphens for directory names.
2. Add a link to the prompt in the section index and mark it **Awaiting solution**. Commit the prompt and the index update together.
3. When the solution is ready, put the explanation and code in the exercise's `solution/` directory. Link to it from the prompt, change the index status to **Solved**, and commit these changes separately.

Use the [exercise template](templates/exercise.md) and [solution template](templates/solution.md) when adding exercises. Keep each tutorial and its sample code together in the relevant topic directory.
