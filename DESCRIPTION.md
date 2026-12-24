# What each and every service/worker does?
1. **Audio Ingestor** -> Takes care of generating presigned url, writing to `audio_file` table and outbox table. Also, takes care of updating the complaint status (`resolved` [FALSE -> TRUE] and `resolved_at`)
2. **Outbox Relay worker** -> A go routine inside audio ingestor that publishes to `audio.topic` subject in NATS JetStream.
3. **Renderer service** -> Displays inferenced data to frontend via SSE (Server sent event) [I mean, come on, this sends data taken from inference worker via NATS Jetstream topic, and pushes it to frontend via SSE....easy peasy]
4. **History service** -> Handles Train wise, month wise complaints history.
5. **Inference worker** -> Verifies the claims (surely, this platform should not turn into fake news store), does TTS inference (using gnani ai models or sarvam ai models [Yeah, I have not seen which one is cheaper, just bear with me for a couple of days]).
6. **db writer** -> Writes the final inference worker results to a postgreSQL database, for history service to query. Ceveat: History service will query the READ replica and not the primary db..So, REPLICATION LAG stuff, which I will implement asap.
7. **Data collector** -> A worker that will be triggered by a cron job at 3am in the morning everyday; takes logs, traces and business flow stuff from the entire application, and writes nice summaries and stuff to an append only database with timestamp (most probably timescaleDB...ong, the name is clear by itself)
8. **Audit worker** -> A worker that will be triggered by a cron job at the last day of the month at 4am, which will read from the above database, generate a nice report with charts and stuff, send email to a railway official (this will be implemented later, because I don't have connections in IR, and need to gain some attention so that the big guys notice railRant and adopt it.....)
# Some of the weird decisions that I took
1. ***NATS Jetstream*** -> It's cheaper when self hosted...I don't want a sumo wrestler named `Apache Kafka` to drink up the entire RAM.
2. ***Outbox relay worker as a go routine*** -> Why waste even 10-20MB of RAM when I can let a tiny go routine (in kb) do the same task. (Not a microservices larper btw...)
3. ***Why does db writer even exist*** -> Because inference worker is prone to failure. I can't let the poor thing handle everything and end up with a half baked database.
4. ***Why do data collector and audit workers exist separately*** -> They are not part of the day to day flow.
5. ***Why 3am and 4am*** -> Passenger trains are less during those hours. *Source: Trust me bro [just search it up pleaseeeeeeeee]*
