import com.nexvary.recorder.camera.SegmentTimeline
import java.util.UUID

// Feed only ffprobe keyframe flags and presentation timestamps from synthetic media.
fun main() {
    val session = UUID.randomUUID().toString()
    val timeline = SegmentTimeline(30)
    val segments = linkedSetOf<String>()
    generateSequence(::readLine).forEach {
        val fields = it.split(',')
        if (fields.size >= 2 && fields[0] in listOf("0","1")) {
            val pts = (fields[1].toDouble() * 1_000_000).toLong()
            if (timeline.acceptVideo(pts, fields[0] == "1")) {
                val job = SegmentTimeline.jobId(session,timeline.index)
                check(segments.add(job))
                check(SegmentTimeline.jobId(session,timeline.index) == job)
            }
        }
    }
    check(segments.size == 3)
    check(!SegmentTimeline.enoughSpace(1024,0))
    println(session)
    segments.forEach(::println)
}
