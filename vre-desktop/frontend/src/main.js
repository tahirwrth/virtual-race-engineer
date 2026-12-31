import { StartAC, Replay, StartRecording, StopRecording, StopStream } from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';

const status = document.getElementById('status');
const recordingButton = document.getElementById('recordingButton');
let isRecording = false;

// button handling, from index.html
// start Assetto Corsa button
document.getElementById('ACbutton').onclick = async () => {
    status.textContent = await StartAC('127.0.0.1:9996');
};
// replay csv button
document.getElementById('replayButton').onclick = async () => {
    status.textContent = await Replay(1.0);
};

// recording button
recordingButton.onclick = async () => {
    if (!isRecording) {
        const res = await StartRecording();
        status.textContent = res;
        if (res.startsWith('Recording')) {
            isRecording = true;
            recordingButton.textContent = 'Stop Recording';
        }
    } else {
        status.textContent = await StopRecording();
        isRecording = false;
        recordingButton.textContent = 'Start Recording';
    }
};

// stop button
document.getElementById('stopButton').onclick = async () => {
    await StopStream();
    status.textContent = 'Stopped';
};

// Telemetry Frames
EventsOn('telemetry', (d) => {
    document.getElementById('gear').textContent = d.Gear === -1 ? 'R' : d.Gear === 0 ? 'N' : d.Gear;
    document.getElementById('speed').textContent = Math.round(d.Speed * 3.6);
    document.getElementById('rpm').textContent = Math.round(d.RPM);
    document.getElementById('throttle').style.height = (d.Throttle * 100) + '%';
    document.getElementById('brake').style.height = (d.Brake * 100) + '%';
    document.getElementById('clutch').style.height = (d.Clutch * 100) + '%';
    document.getElementById('lateralG').textContent = d.LateralG.toFixed(2);
    document.getElementById('longitudinalG').textContent = d.LongitudinalG.toFixed(2);
});

EventsOn('status', (msg) => { status.textContent = msg; });