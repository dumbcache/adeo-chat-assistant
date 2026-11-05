BEGIN
    ORDS.DEFINE_MODULE(
        p_module_name    => 'adeo_chat_assistant',
        p_base_path      => 'api/assist/',
        p_items_per_page => 25,
        p_status         => 'PUBLISHED',
        p_comments       => 'REST API for Adeo Chat Assistant'
    );

    COMMIT;
END;
/

BEGIN
    ORDS.DEFINE_TEMPLATE(
        p_module_name => 'adeo_chat_assistant',
        p_pattern     => 'conversations',
        p_comments    => 'Conversation collection'
    );

    COMMIT;
END;
/

BEGIN
    ORDS.DEFINE_HANDLER(
        p_module_name   => 'adeo_chat_assistant',
        p_pattern       => 'conversations',
        p_method        => 'POST',
        p_source_type   => ORDS.SOURCE_TYPE_PLSQL,
        p_mimes_allowed => 'application/json',
        p_source        => q'~
DECLARE
    l_body        CLOB;
    l_user_id     VARCHAR2(255);
    l_id          VARCHAR2(36);
    l_title       VARCHAR2(500);
    l_created_at  TIMESTAMP;
    l_updated_at  TIMESTAMP;

    l_status      NUMBER := 201;
    l_error       VARCHAR2(4000);
BEGIN
    -- Read and parse the request body
    l_body := :body_text;

    BEGIN
        APEX_JSON.PARSE(l_body);
    EXCEPTION
        WHEN OTHERS THEN
            l_status := 400;
            l_error := 'Invalid JSON request body';
    END;

    IF l_status = 201 THEN
        BEGIN
            l_user_id := APEX_JSON.GET_VARCHAR2(p_path => 'userId');
            l_id      := APEX_JSON.GET_VARCHAR2(p_path => 'id');
            l_title   := APEX_JSON.GET_VARCHAR2(p_path => 'title');

            -- Validate required fields
            IF l_user_id IS NULL OR TRIM(l_user_id) IS NULL
               OR l_id IS NULL OR TRIM(l_id) IS NULL
               OR l_title IS NULL OR TRIM(l_title) IS NULL
            THEN
                l_status := 400;
                l_error := 'userId, id and title are required';

            ELSIF LENGTH(l_user_id) > 255
               OR LENGTH(l_id) > 36
               OR LENGTH(l_title) > 500
            THEN
                l_status := 400;
                l_error := 'One or more fields exceed the allowed length';

            ELSE
                INSERT INTO CHAT_CONVERSATIONS (
                    ID,
                    USER_ID,
                    TITLE
                )
                VALUES (
                    l_id,
                    l_user_id,
                    l_title
                )
                RETURNING CREATED_AT, UPDATED_AT
                INTO l_created_at, l_updated_at;
            END IF;

        EXCEPTION
            WHEN DUP_VAL_ON_INDEX THEN
                l_status := 409;
                l_error := 'Conversation ID already exists';

            WHEN OTHERS THEN
                l_status := 500;
                l_error := SQLERRM;
        END;
    END IF;

    -- Set HTTP response status
    :status_code := l_status;

    -- Build JSON response
    OWA_UTIL.MIME_HEADER('application/json', TRUE);

    APEX_JSON.OPEN_OBJECT;

    IF l_status = 201 THEN
        APEX_JSON.WRITE('id', l_id);
        APEX_JSON.WRITE('userId', l_user_id);
        APEX_JSON.WRITE('title', l_title);

        APEX_JSON.WRITE(
            'createdAt',
            TO_CHAR(l_created_at, 'YYYY-MM-DD"T"HH24:MI:SS.FF3')
        );

        APEX_JSON.WRITE(
            'updatedAt',
            TO_CHAR(l_updated_at, 'YYYY-MM-DD"T"HH24:MI:SS.FF3')
        );
    ELSE
        APEX_JSON.WRITE('error', l_error);
    END IF;

    APEX_JSON.CLOSE_OBJECT;

END;
~'
    );

    COMMIT;
END;
/

BEGIN
    ORDS.DEFINE_HANDLER(
        p_module_name   => 'adeo_chat_assistant',
        p_pattern       => 'conversations',
        p_method        => 'GET',
        p_source_type   => ORDS.SOURCE_TYPE_PLSQL,
        p_mimes_allowed => 'application/json',
        p_source        => q'~
DECLARE
    l_user_id VARCHAR2(255);
BEGIN
    -- Read userId from query parameter
    l_user_id := :userId;

    -- Validate required parameter
    IF l_user_id IS NULL OR TRIM(l_user_id) IS NULL THEN
        :status_code := 400;

        OWA_UTIL.MIME_HEADER('application/json', TRUE);

        APEX_JSON.OPEN_OBJECT;
        APEX_JSON.WRITE(
            'error',
            'userId query parameter is required'
        );
        APEX_JSON.CLOSE_OBJECT;

        RETURN;
    END IF;

    :status_code := 200;

    OWA_UTIL.MIME_HEADER('application/json', TRUE);

    -- Return a plain JSON array
    APEX_JSON.OPEN_ARRAY;

    FOR rec IN (
        SELECT
            ID,
            TITLE,
            CREATED_AT,
            UPDATED_AT
        FROM CHAT_CONVERSATIONS
        WHERE USER_ID = l_user_id
        ORDER BY UPDATED_AT DESC
    )
    LOOP
        APEX_JSON.OPEN_OBJECT;

        APEX_JSON.WRITE('id', rec.ID);
        APEX_JSON.WRITE('title', rec.TITLE);

        APEX_JSON.WRITE(
            'createdAt',
            TO_CHAR(
                rec.CREATED_AT,
                'YYYY-MM-DD"T"HH24:MI:SS.FF3'
            )
        );

        APEX_JSON.WRITE(
            'updatedAt',
            TO_CHAR(
                rec.UPDATED_AT,
                'YYYY-MM-DD"T"HH24:MI:SS.FF3'
            )
        );

        APEX_JSON.CLOSE_OBJECT;
    END LOOP;

    APEX_JSON.CLOSE_ARRAY;

END;
~'
    );

    COMMIT;
END;
/

BEGIN
    ORDS.DEFINE_TEMPLATE(
        p_module_name => 'adeo_chat_assistant',
        p_pattern     => 'conversations/:id',
        p_comments    => 'Individual conversation resource'
    );

    COMMIT;
END;
/

BEGIN
    ORDS.DEFINE_HANDLER(
        p_module_name   => 'adeo_chat_assistant',
        p_pattern       => 'conversations/:id',
        p_method        => 'PATCH',
        p_source_type   => ORDS.SOURCE_TYPE_PLSQL,
        p_mimes_allowed => 'application/json',
        p_source        => q'~
DECLARE
    l_id          VARCHAR2(36);
    l_user_id     VARCHAR2(255);
    l_title       VARCHAR2(500);
    l_created_at  TIMESTAMP;
    l_updated_at  TIMESTAMP;
    l_status      NUMBER := 200;
    l_error       VARCHAR2(4000);
BEGIN
    -- Read path and query parameters
    l_id      := :id;
    l_user_id := :userId;

    -- Validate required parameters
    IF l_id IS NULL OR TRIM(l_id) IS NULL THEN
        l_status := 400;
        l_error := 'Conversation ID is required';

    ELSIF l_user_id IS NULL OR TRIM(l_user_id) IS NULL THEN
        l_status := 400;
        l_error := 'userId query parameter is required';

    ELSE
        -- Parse request body
        BEGIN
            APEX_JSON.PARSE(:body_text);
            l_title := APEX_JSON.GET_VARCHAR2(p_path => 'title');
        EXCEPTION
            WHEN OTHERS THEN
                l_status := 400;
                l_error := 'Invalid JSON request body';
        END;

        -- Validate title
        IF l_status = 200 THEN
            IF l_title IS NULL OR TRIM(l_title) IS NULL THEN
                l_status := 400;
                l_error := 'title is required';

            ELSIF LENGTH(l_title) > 500 THEN
                l_status := 400;
                l_error := 'Title cannot exceed 500 characters';
            END IF;
        END IF;
    END IF;

    -- Update only if the conversation belongs to this user
    IF l_status = 200 THEN
        UPDATE CHAT_CONVERSATIONS
        SET
            TITLE = l_title,
            UPDATED_AT = SYSTIMESTAMP
        WHERE
            ID = l_id
            AND USER_ID = l_user_id;

        IF SQL%ROWCOUNT = 0 THEN
            l_status := 404;
            l_error := 'Conversation not found';
        ELSE
            SELECT
                CREATED_AT,
                UPDATED_AT
            INTO
                l_created_at,
                l_updated_at
            FROM CHAT_CONVERSATIONS
            WHERE ID = l_id
              AND USER_ID = l_user_id;
        END IF;
    END IF;

    -- Set HTTP status
    :status_code := l_status;

    OWA_UTIL.MIME_HEADER('application/json', TRUE);

    -- Build response
    APEX_JSON.OPEN_OBJECT;

    IF l_status = 200 THEN
        APEX_JSON.WRITE('id', l_id);
        APEX_JSON.WRITE('userId', l_user_id);
        APEX_JSON.WRITE('title', l_title);

        APEX_JSON.WRITE(
            'createdAt',
            TO_CHAR(
                l_created_at,
                'YYYY-MM-DD"T"HH24:MI:SS.FF3'
            )
        );

        APEX_JSON.WRITE(
            'updatedAt',
            TO_CHAR(
                l_updated_at,
                'YYYY-MM-DD"T"HH24:MI:SS.FF3'
            )
        );
    ELSE
        APEX_JSON.WRITE('error', l_error);
    END IF;

    APEX_JSON.CLOSE_OBJECT;

EXCEPTION
    WHEN OTHERS THEN
        :status_code := 500;

        OWA_UTIL.MIME_HEADER('application/json', TRUE);

        APEX_JSON.OPEN_OBJECT;
        APEX_JSON.WRITE('error', 'Unable to update conversation');
        APEX_JSON.CLOSE_OBJECT;
END;
~'
    );

    COMMIT;
END;
/


BEGIN
    ORDS.DEFINE_HANDLER(
        p_module_name   => 'adeo_chat_assistant',
        p_pattern       => 'conversations/:id',
        p_method        => 'DELETE',
        p_source_type   => ORDS.SOURCE_TYPE_PLSQL,
        p_mimes_allowed => 'application/json',
        p_source        => q'~
DECLARE
    l_id      VARCHAR2(36);
    l_user_id VARCHAR2(255);
    l_status  NUMBER := 204;
    l_error   VARCHAR2(4000);
BEGIN
    l_id      := :id;
    l_user_id := :userId;

    -- Validate parameters
    IF l_id IS NULL OR TRIM(l_id) IS NULL THEN
        l_status := 400;
        l_error := 'Conversation ID is required';

    ELSIF l_user_id IS NULL OR TRIM(l_user_id) IS NULL THEN
        l_status := 400;
        l_error := 'userId query parameter is required';

    ELSE
        DELETE FROM CHAT_CONVERSATIONS
        WHERE ID = l_id
          AND USER_ID = l_user_id;

        IF SQL%ROWCOUNT = 0 THEN
            l_status := 404;
            l_error := 'Conversation not found';
        END IF;
    END IF;

    :status_code := l_status;

    IF l_status = 204 THEN
        -- No response body for successful deletion
        RETURN;
    END IF;

    OWA_UTIL.MIME_HEADER('application/json', TRUE);

    APEX_JSON.OPEN_OBJECT;
    APEX_JSON.WRITE('error', l_error);
    APEX_JSON.CLOSE_OBJECT;

EXCEPTION
    WHEN OTHERS THEN
        :status_code := 500;

        OWA_UTIL.MIME_HEADER('application/json', TRUE);

        APEX_JSON.OPEN_OBJECT;
        APEX_JSON.WRITE('error', 'Unable to delete conversation');
        APEX_JSON.CLOSE_OBJECT;
END;
~'
    );

    COMMIT;
END;
/

BEGIN
    ORDS.DEFINE_TEMPLATE(
        p_module_name => 'adeo_chat_assistant',
        p_pattern     => 'conversations/:id/messages',
        p_comments    => 'Messages belonging to a conversation'
    );

    COMMIT;
END;
/

BEGIN
    ORDS.DEFINE_HANDLER(
        p_module_name   => 'adeo_chat_assistant',
        p_pattern       => 'conversations/:id/messages',
        p_method        => 'GET',
        p_source_type   => ORDS.SOURCE_TYPE_PLSQL,
        p_mimes_allowed => 'application/json',
        p_source        => q'~
DECLARE
    l_id       VARCHAR2(36);
    l_user_id  VARCHAR2(255);
    l_count    NUMBER;
BEGIN
    -- Read path and query parameters
    l_id      := :id;
    l_user_id := :userId;

    -- Validate parameters
    IF l_id IS NULL OR TRIM(l_id) IS NULL
       OR l_user_id IS NULL OR TRIM(l_user_id) IS NULL
    THEN
        :status_code := 400;

        OWA_UTIL.MIME_HEADER('application/json', TRUE);

        APEX_JSON.OPEN_OBJECT;
        APEX_JSON.WRITE(
            'error',
            'Conversation ID and userId are required'
        );
        APEX_JSON.CLOSE_OBJECT;

        RETURN;
    END IF;

    -- Verify conversation ownership
    SELECT COUNT(*)
    INTO l_count
    FROM CHAT_CONVERSATIONS
    WHERE ID = l_id
      AND USER_ID = l_user_id;

    IF l_count = 0 THEN
        :status_code := 404;

        OWA_UTIL.MIME_HEADER('application/json', TRUE);

        APEX_JSON.OPEN_OBJECT;
        APEX_JSON.WRITE('error', 'Conversation not found');
        APEX_JSON.CLOSE_OBJECT;

        RETURN;
    END IF;

    :status_code := 200;

    OWA_UTIL.MIME_HEADER('application/json', TRUE);

    -- Return messages as a plain JSON array
    APEX_JSON.OPEN_ARRAY;

    FOR rec IN (
        SELECT
            M.ID,
            M.SEQUENCE_NO,
            M.ROLE,
            M.CONTENT,
            M.TOOL_CALLS,
            M.TOOL_CALL_ID,
            M.CREATED_AT
        FROM CHAT_MESSAGES M
        JOIN CHAT_CONVERSATIONS C
            ON C.ID = M.CONVERSATION_ID
        WHERE C.ID = l_id
          AND C.USER_ID = l_user_id
        ORDER BY M.SEQUENCE_NO ASC
    )
    LOOP
        APEX_JSON.OPEN_OBJECT;

        APEX_JSON.WRITE('id', rec.ID);
        APEX_JSON.WRITE('sequenceNo', rec.SEQUENCE_NO);
        APEX_JSON.WRITE('role', rec.ROLE);
        APEX_JSON.WRITE('content', rec.CONTENT);
        APEX_JSON.WRITE('toolCalls', rec.TOOL_CALLS);
        APEX_JSON.WRITE('toolCallId', rec.TOOL_CALL_ID);

        APEX_JSON.WRITE(
            'createdAt',
            TO_CHAR(
                rec.CREATED_AT,
                'YYYY-MM-DD"T"HH24:MI:SS.FF3'
            )
        );

        APEX_JSON.CLOSE_OBJECT;
    END LOOP;

    APEX_JSON.CLOSE_ARRAY;

END;
~'
    );

    COMMIT;
END;
/

BEGIN
    ORDS.DEFINE_HANDLER(
        p_module_name   => 'adeo_chat_assistant',
        p_pattern       => 'conversations/:id/messages',
        p_method        => 'POST',
        p_source_type   => ORDS.SOURCE_TYPE_PLSQL,
        p_mimes_allowed => 'application/json',
        p_source        => q'~
DECLARE
    l_conversation_id VARCHAR2(36);
    l_user_id         VARCHAR2(255);

    l_message_id      VARCHAR2(36);
    l_role            VARCHAR2(20);
    l_content         CLOB;
    l_tool_calls      CLOB;
    l_tool_call_id    VARCHAR2(255);

    l_sequence_no     NUMBER;
    l_created_at      TIMESTAMP;
    l_status          NUMBER := 201;
    l_error           VARCHAR2(4000);

    l_body            CLOB;
    l_locked_id       VARCHAR2(36);
BEGIN
    SAVEPOINT message_insert_start;

    -- Read path and query parameters
    l_conversation_id := :id;
    l_user_id := :userId;

    -- Validate required parameters
    IF l_conversation_id IS NULL
       OR TRIM(l_conversation_id) IS NULL
       OR l_user_id IS NULL
       OR TRIM(l_user_id) IS NULL
    THEN
        l_status := 400;
        l_error := 'Conversation ID and userId are required';
    ELSE
        -- Read and parse request body
        l_body := :body_text;

        BEGIN
            APEX_JSON.PARSE(l_body);

            l_message_id   := APEX_JSON.GET_VARCHAR2(p_path => 'id');
            l_role          := APEX_JSON.GET_VARCHAR2(p_path => 'role');
            l_content       := APEX_JSON.GET_CLOB(p_path => 'content');
            l_tool_call_id  := APEX_JSON.GET_VARCHAR2(p_path => 'toolCallId');

            -- Extract toolCalls as JSON text
            l_tool_calls := JSON_QUERY(
                l_body,
                '$.toolCalls'
                RETURNING CLOB
            );

        EXCEPTION
            WHEN OTHERS THEN
                l_status := 400;
                l_error := 'Invalid JSON request body';
        END;

        -- Validate message fields
        IF l_status = 201 THEN

            IF l_message_id IS NULL
               OR TRIM(l_message_id) IS NULL
               OR l_role IS NULL
               OR TRIM(l_role) IS NULL
            THEN
                l_status := 400;
                l_error := 'Message id and role are required';

            ELSIF LENGTH(l_message_id) > 36 THEN
                l_status := 400;
                l_error := 'Message ID exceeds the allowed length';

            ELSIF l_role NOT IN ('user', 'assistant', 'tool', 'system') THEN
                l_status := 400;
                l_error := 'Invalid message role';

            ELSIF l_role IN ('user', 'system') AND l_content IS NULL THEN
                l_status := 400;
                l_error := 'Content is required for this role';

            ELSIF l_role = 'tool'
                  AND (l_content IS NULL OR l_tool_call_id IS NULL)
            THEN
                l_status := 400;
                l_error := 'Tool messages require content and toolCallId';

            ELSIF l_role = 'assistant'
                  AND l_content IS NULL
                  AND l_tool_calls IS NULL
            THEN
                l_status := 400;
                l_error := 'Assistant messages require content or toolCalls';

            ELSIF l_role = 'assistant'
                  AND l_tool_call_id IS NOT NULL
            THEN
                l_status := 400;
                l_error := 'toolCallId is not valid for assistant messages';

            ELSIF l_tool_call_id IS NOT NULL
                  AND LENGTH(l_tool_call_id) > 255
            THEN
                l_status := 400;
                l_error := 'Tool call ID exceeds the allowed length';
            END IF;
        END IF;
    END IF;

    -- Verify ownership and lock the conversation
    IF l_status = 201 THEN
        BEGIN
            SELECT ID
            INTO l_locked_id
            FROM CHAT_CONVERSATIONS
            WHERE ID = l_conversation_id
              AND USER_ID = l_user_id
            FOR UPDATE;

        EXCEPTION
            WHEN NO_DATA_FOUND THEN
                l_status := 404;
                l_error := 'Conversation not found';
        END;
    END IF;

    -- Insert message after acquiring the conversation lock
    IF l_status = 201 THEN

        SELECT NVL(MAX(SEQUENCE_NO), 0) + 1
        INTO l_sequence_no
        FROM CHAT_MESSAGES
        WHERE CONVERSATION_ID = l_conversation_id;

        INSERT INTO CHAT_MESSAGES (
            ID,
            CONVERSATION_ID,
            SEQUENCE_NO,
            ROLE,
            CONTENT,
            TOOL_CALLS,
            TOOL_CALL_ID
        )
        VALUES (
            l_message_id,
            l_conversation_id,
            l_sequence_no,
            l_role,
            l_content,
            l_tool_calls,
            l_tool_call_id
        )
        RETURNING CREATED_AT
        INTO l_created_at;

        -- Update conversation activity timestamp
        UPDATE CHAT_CONVERSATIONS
        SET UPDATED_AT = SYSTIMESTAMP
        WHERE ID = l_conversation_id
          AND USER_ID = l_user_id;
    END IF;

    -- Set HTTP status
    :status_code := l_status;

    OWA_UTIL.MIME_HEADER('application/json', TRUE);

    -- Build response
    APEX_JSON.OPEN_OBJECT;

    IF l_status = 201 THEN
        APEX_JSON.WRITE('id', l_message_id);
        APEX_JSON.WRITE('conversationId', l_conversation_id);
        APEX_JSON.WRITE('sequenceNo', l_sequence_no);
        APEX_JSON.WRITE('role', l_role);
        APEX_JSON.WRITE('content', l_content);
        APEX_JSON.WRITE('toolCalls', l_tool_calls);
        APEX_JSON.WRITE('toolCallId', l_tool_call_id);

        APEX_JSON.WRITE(
            'createdAt',
            TO_CHAR(
                l_created_at,
                'YYYY-MM-DD"T"HH24:MI:SS.FF3'
            )
        );
    ELSE
        APEX_JSON.WRITE('error', l_error);
    END IF;

    APEX_JSON.CLOSE_OBJECT;

EXCEPTION
    WHEN DUP_VAL_ON_INDEX THEN
        ROLLBACK TO message_insert_start;

        :status_code := 409;

        OWA_UTIL.MIME_HEADER('application/json', TRUE);

        APEX_JSON.OPEN_OBJECT;
        APEX_JSON.WRITE('error', 'Message ID already exists');
        APEX_JSON.CLOSE_OBJECT;

    WHEN OTHERS THEN
        ROLLBACK TO message_insert_start;

        :status_code := 500;

        OWA_UTIL.MIME_HEADER('application/json', TRUE);

        APEX_JSON.OPEN_OBJECT;
        APEX_JSON.WRITE('error', 'Unable to create message');
        APEX_JSON.CLOSE_OBJECT;
END;
~'
    );

    COMMIT;
END;
/


BEGIN
    ORDS.DEFINE_TEMPLATE(
        p_module_name => 'adeo.chat.assist',
        p_pattern     => 'action-catalog'
    );

    COMMIT;
END;
/

BEGIN
    ORDS.DEFINE_HANDLER(
        p_module_name => 'adeo.chat.assist',
        p_pattern     => 'action-catalog',
        p_method      => 'GET',
        p_source_type => ORDS.SOURCE_TYPE_PLSQL,
        p_source      => q'~
DECLARE
    l_catalog CLOB;
BEGIN
    SELECT CATALOG_JSON
    INTO l_catalog
    FROM ACTION_CATALOG
    WHERE CATALOG_ID = 1;

    OWA_UTIL.MIME_HEADER('application/json', TRUE);

    HTP.PRN(l_catalog);

EXCEPTION
    WHEN NO_DATA_FOUND THEN
        :status_code := 404;

        OWA_UTIL.MIME_HEADER('application/json', TRUE);
        HTP.PRN('{"error":"Action catalog not found"}');
END;
~'
    );

    COMMIT;
END;
/

BEGIN
    ORDS.DEFINE_HANDLER(
        p_module_name => 'adeo.chat.assist',
        p_pattern     => 'action-catalog',
        p_method      => 'PUT',
        p_source_type => ORDS.SOURCE_TYPE_PLSQL,
        p_source      => q'~
DECLARE
    l_catalog CLOB;
    l_json    JSON_OBJECT_T;
BEGIN
    l_catalog := :body_text;

    IF l_catalog IS NULL THEN
        :status_code := 400;

        OWA_UTIL.MIME_HEADER('application/json', TRUE);
        HTP.PRN('{"error":"Request body is required"}');
        RETURN;
    END IF;

    -- Validate JSON and ensure the root is an object.
    l_json := JSON_OBJECT_T.PARSE(l_catalog);

    MERGE INTO ACTION_CATALOG target
    USING (SELECT 1 AS CATALOG_ID FROM DUAL) source
    ON (target.CATALOG_ID = source.CATALOG_ID)

    WHEN MATCHED THEN
        UPDATE SET
            target.CATALOG_JSON = l_catalog,
            target.UPDATED_AT = SYSTIMESTAMP

    WHEN NOT MATCHED THEN
        INSERT (CATALOG_ID, CATALOG_JSON, UPDATED_AT)
        VALUES (1, l_catalog, SYSTIMESTAMP);

    COMMIT;

    :status_code := 200;

    OWA_UTIL.MIME_HEADER('application/json', TRUE);
    HTP.PRN('{"message":"Action catalog updated successfully"}');

EXCEPTION
    WHEN OTHERS THEN
        ROLLBACK;

        :status_code := 400;

        OWA_UTIL.MIME_HEADER('application/json', TRUE);
        HTP.PRN('{"error":"Invalid action catalog or database error"}');
END;
~'
    );

    COMMIT;
END;
/