# Function
A simple proof-of-concept implementation of a Cloud Function (something like the Azure Function or AWS Lambda)

## Idea
Cloud Function is basically consists of 2 component: 
1. the Runtime 
The Runtime is the one that run and sandbox your running instance. 
2. the Dispatcher.
The Dispatcher is the one that polls the event (i.e. HttpEvent, EventGridEvent, ScheduledEvent, etc)
and for each incoming event it will prepare the runtime to run you function application and invoke the function.
Furthermore in the preparation of the runtime the dispatcher may also manage multiple instance of compute
and pick one based on resource availability, priority, etc to run your function.
