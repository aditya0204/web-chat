$(document).ready(function (){
    const socket = io();
    let currentRoom = null;

    // Create room
    $('#createRoom').click(() => {
        socket.emit('create_room');
    });

    socket.on('room_created', roomId => {
        currentRoom = roomId;
        $('#roomDisplay').text('Room ID: ' + roomId + ' (Share with friends)');
        $('#welcomeSection').addClass('d-none');
        $('#chatSection').removeClass('d-none');
    });

    // Join room
    $('#joinRoom').click(() => {
        const roomId = $('#roomIdInput').val().trim();
        if (roomId) socket.emit('join_room', roomId);
    });

    socket.on('joined', data => {
        currentRoom = data.room;
        $('#roomDisplay').text('Joined Room: ' + data.room);
        $('#welcomeSection').addClass('d-none');
        $('#chatSection').removeClass('d-none');
    });

    socket.on('error', msg => alert(msg));

    // Send message
    $('#chatForm').submit(e => {
        e.preventDefault();
        if (!currentRoom) return alert('Join or create a room first!');
        const msg = $('#m').val();
        if (msg.trim()) {
            socket.emit('message', { room: currentRoom, msg });
            $('#m').val('');
        }
    });

    // Receive message
    socket.on('message', data => {
        $('#messages').append(`<li class="list-group-item"><strong>${data.user}:</strong> ${data.msg}</li>`);
        const messages = $('#messages');
        messages.scrollTop(messages[0].scrollHeight);
    });
    // Copy Room ID
    $('#copyBtn').click(() => {
        const roomText = $('#roomDisplay').text();
        const roomId = roomText.match(/[0-9a-fA-F\-]{36}/); // Extract UUID
        if (roomId) {
            navigator.clipboard.writeText(roomId[0]).then(() => {
                $('#copyBtn').text('Copied!');
                setTimeout(() => $('#copyBtn').text('Copy'), 1500);
            });
        }
    });

})