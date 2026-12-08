import "@typespec/http";
import "@typespec/openapi";

using Http;
using OpenAPI;

/** musculus の API。 */
@service(#{ title: "musculus API" })
@route("/api")
namespace Musculus;

/** サーバーの稼働状態。 */
model Health {
  status: "ok";
}

/** サーバーが動いているかを確認する。 */
@route("/health")
@get
op getHealth(): Health | Error;

@error
model Error {
  message: string;
}

model Exercise {
  @visibility(Lifecycle.Read)
  @format("uuid")
  id: string;
  name: string;
  bodyPart: string;
  @visibility(Lifecycle.Read)
  createdAt: utcDateTime;
}

model ExerciseList {
  items: Exercise[]
}

@route("/exercises")
interface Exercises {
  @get
  @operationId("listExercises")
  list(): ExerciseList | Error;

  @get
  @operationId("getExercise")
  get(@path @format("uuid") id: string): Exercise | Error;

  @post
  @operationId("createExercise")
  create(@body exercise: Create<Exercise>): Exercise | Error;
}

model WorkoutSet {
  @visibility(Lifecycle.Read)
  @format("uuid")
  id: string;
  @format("uuid")
  exerciseId: string;
  performedAt: utcDateTime;
  weight: float64;
  reps: int32;
  memo: string;
  @visibility(Lifecycle.Read)
  createdAt: utcDateTime;
}

model CreateWorkoutSet {
  ...OmitProperties<Create<WorkoutSet>, "memo">;
  memo?: string;
}

model WorkoutSetList {
  items: WorkoutSet[];
}

@route("/workout-sets")
interface WorkoutSets {
  @get
  @operationId("listWorkoutSets")
  list(): WorkoutSetList | Error;

  @get
  @operationId("getWorkoutSet")
  get(@path @format("uuid") id: string): WorkoutSet | Error;

  @post
  @operationId("createWorkoutSet")
  create(@body workoutSet: CreateWorkoutSet): WorkoutSet | Error;
}
